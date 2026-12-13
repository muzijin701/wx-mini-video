//go:build !windows

package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// HardenPermissions tightens permissions on existing app-owned sensitive directories
// and files on Unix platforms (0700 for directories, 0600 for files), without
// following symlinks or touching user download directories.
func (c *Config) HardenPermissions() (string, error) {
	if c == nil || c.DataDir == "" {
		return "", nil
	}
	var warning string
	recordWarning := func(w string) {
		if warning == "" && w != "" {
			warning = w
		}
	}

	dirs := []string{
		c.DataDir,
		c.LogsDir(),
		c.FFmpegLogsDir(),
		c.CertDir(),
	}
	for _, dir := range dirs {
		w, err := tightenPathMode(dir, true, 0o700)
		if err != nil {
			return warning, err
		}
		recordWarning(w)
	}

	files := []string{
		c.FullPath,
		c.HistoryPath(),
		filepath.Join(c.CertDir(), "root-ca.pem"),
		filepath.Join(c.LogsDir(), "app.log"),
		filepath.Join(c.LogsDir(), "app.log.prev"),
		filepath.Join(c.LogsDir(), "sniffer.jsonl"),
		filepath.Join(c.LogsDir(), "sniffer.jsonl.prev"),
	}
	for _, file := range files {
		w, err := tightenPathMode(file, false, 0o600)
		if err != nil {
			return warning, err
		}
		recordWarning(w)
	}

	if entries, err := os.ReadDir(c.FFmpegLogsDir()); err == nil {
		for _, entry := range entries {
			if !strings.HasSuffix(strings.ToLower(entry.Name()), ".log") {
				continue
			}
			w, err := tightenPathMode(filepath.Join(c.FFmpegLogsDir(), entry.Name()), false, 0o600)
			if err != nil {
				return warning, err
			}
			recordWarning(w)
		}
	}
	return warning, nil
}

func tightenPathMode(path string, expectDir bool, mode os.FileMode) (string, error) {
	if path == "" {
		return "", nil
	}
	info, err := os.Lstat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	if isUnsafeLinkInfo(info) {
		return "", fmt.Errorf("拒绝调整符号链接权限: %s", path)
	}
	if expectDir {
		if !info.IsDir() {
			return "", nil
		}
	} else if !info.Mode().IsRegular() {
		return "", nil
	}
	if info.Mode().Perm() == mode {
		return "", nil
	}
	if err := os.Chmod(path, mode); err != nil {
		if isUnsupportedChmodErr(err) {
			return fmt.Sprintf("安全提醒: 当前文件系统不支持收紧权限（%s），请妥善保护数据目录，勿对外分享。", path), nil
		}
		return "", err
	}
	return "", nil
}

func isUnsupportedChmodErr(err error) bool {
	return errors.Is(err, syscall.ENOTSUP) ||
		errors.Is(err, syscall.EOPNOTSUPP) ||
		errors.Is(err, syscall.ENOSYS) ||
		errors.Is(err, syscall.EINVAL)
}
