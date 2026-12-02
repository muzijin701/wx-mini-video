package logging

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const (
	AppLogLimit     int64 = 1 << 20 // 1 MiB
	SnifferLogLimit int64 = 2 << 20 // 2 MiB
	MaxFFmpegLogs         = 20

	AppLogFileName     = "app.log"
	SnifferLogFileName = "sniffer.jsonl"
)

// RotatingWriter is a thread-safe append-only file writer that rejects symlinks
// and atomically rotates oversized logs to a single `.prev` backup.
type RotatingWriter struct {
	path   string
	limit  int64
	mu     sync.Mutex
	file   *os.File
	size   int64
	closed bool
}

// NewRotatingWriter creates a lazy writer that rotates to `<path>.prev` when exceeding limit.
func NewRotatingWriter(path string, limit int64) *RotatingWriter {
	return &RotatingWriter{path: path, limit: limit}
}

func (w *RotatingWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return 0, os.ErrClosed
	}
	if w.path == "" {
		return 0, fmt.Errorf("log path is empty")
	}
	if w.file == nil {
		if err := w.openLocked(); err != nil {
			return 0, err
		}
	}
	if w.limit > 0 && w.size > 0 && w.size+int64(len(p)) > w.limit {
		if err := w.closeFileLocked(); err != nil {
			return 0, err
		}
		if err := w.rotateLocked(); err != nil {
			return 0, err
		}
		if err := w.openLocked(); err != nil {
			return 0, err
		}
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	return n, err
}

func (w *RotatingWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closed = true
	return w.closeFileLocked()
}

func (w *RotatingWriter) closeFileLocked() error {
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	w.size = 0
	return err
}

func (w *RotatingWriter) openLocked() error {
	if err := os.MkdirAll(filepath.Dir(w.path), 0o755); err != nil {
		return err
	}
	if info, err := os.Lstat(w.path); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing symlink log file: %s", w.path)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("refusing non-regular log file: %s", w.path)
		}
		if w.limit > 0 && info.Size() > w.limit {
			if err := w.rotateLocked(); err != nil {
				return err
			}
		} else {
			w.size = info.Size()
		}
	} else if !os.IsNotExist(err) {
		return err
	} else {
		w.size = 0
	}

	file, err := os.OpenFile(w.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return err
	}
	if !info.Mode().IsRegular() {
		_ = file.Close()
		return fmt.Errorf("opened log target is not a regular file: %s", w.path)
	}
	w.file = file
	w.size = info.Size()
	return nil
}

func (w *RotatingWriter) rotateLocked() error {
	info, err := os.Lstat(w.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to rotate symlink log file: %s", w.path)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("refusing to rotate non-regular log file: %s", w.path)
	}
	prev := w.path + ".prev"
	if prevInfo, err := os.Lstat(prev); err == nil {
		if prevInfo.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing symlink log backup: %s", prev)
		}
		if !prevInfo.Mode().IsRegular() {
			return fmt.Errorf("refusing non-regular log backup: %s", prev)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(w.path, prev); err != nil {
		return err
	}
	w.size = 0
	return nil
}

// NewAppLogger constructs a text slog.Logger writing to `<logDir>/app.log` bounded at 1 MiB.
func NewAppLogger(logDir string) (*slog.Logger, *RotatingWriter) {
	w := NewRotatingWriter(filepath.Join(logDir, AppLogFileName), AppLogLimit)
	logger := slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo}))
	return logger, w
}

// NewSnifferLogger constructs a JSON slog.Logger writing to `<logDir>/sniffer.jsonl` bounded at 2 MiB.
func NewSnifferLogger(logDir string) (*slog.Logger, *RotatingWriter) {
	w := NewRotatingWriter(filepath.Join(logDir, SnifferLogFileName), SnifferLogLimit)
	logger := slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo}))
	return logger, w
}

// PruneLogDir keeps at most maxFiles newest regular `.log` files in dir and deletes older ones.
func PruneLogDir(dir string, maxFiles int) error {
	if maxFiles <= 0 || dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	type logEntry struct {
		path    string
		name    string
		modTime int64
	}
	var logs []logEntry
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(strings.ToLower(name), ".log") {
			continue
		}
		full := filepath.Join(dir, name)
		info, err := os.Lstat(full)
		if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			continue
		}
		logs = append(logs, logEntry{
			path:    full,
			name:    name,
			modTime: info.ModTime().UnixNano(),
		})
	}
	if len(logs) <= maxFiles {
		return nil
	}
	sort.Slice(logs, func(i, j int) bool {
		if logs[i].modTime != logs[j].modTime {
			return logs[i].modTime > logs[j].modTime
		}
		return logs[i].name > logs[j].name
	})
	var firstErr error
	for _, old := range logs[maxFiles:] {
		if err := os.Remove(old.path); err != nil && !os.IsNotExist(err) && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

var _ io.WriteCloser = (*RotatingWriter)(nil)
