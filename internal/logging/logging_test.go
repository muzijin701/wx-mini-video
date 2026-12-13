package logging

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestRotatingWriterRotatesOnStartupOverLimit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	initial := bytes.Repeat([]byte("a"), 30)
	if err := os.WriteFile(path, initial, 0o600); err != nil {
		t.Fatal(err)
	}

	w := NewRotatingWriter(path, 20)
	t.Cleanup(func() { _ = w.Close() })
	if _, err := w.Write([]byte("fresh\n")); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	prev, err := os.ReadFile(path + ".prev")
	if err != nil {
		t.Fatalf("expected .prev backup: %v", err)
	}
	if !bytes.Equal(prev, initial) {
		t.Fatalf(".prev = %q, want %q", prev, initial)
	}
	cur, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(cur) != "fresh\n" {
		t.Fatalf("current log = %q, want %q", cur, "fresh\n")
	}
}

func TestRotatingWriterRotatesMidRunOverLimit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sniffer.jsonl")
	w := NewRotatingWriter(path, 25)
	t.Cleanup(func() { _ = w.Close() })

	if _, err := w.Write([]byte("line-one-123456\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + ".prev"); !os.IsNotExist(err) {
		t.Fatalf("unexpected early rotation: %v", err)
	}

	if _, err := w.Write([]byte("line-two-triggers-rotate\n")); err != nil {
		t.Fatal(err)
	}
	prev, err := os.ReadFile(path + ".prev")
	if err != nil {
		t.Fatal(err)
	}
	if string(prev) != "line-one-123456\n" {
		t.Fatalf(".prev = %q", prev)
	}
	cur, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(cur) != "line-two-triggers-rotate\n" {
		t.Fatalf("cur = %q", cur)
	}

	if _, err := w.Write([]byte("line-three-overwrites-prev\n")); err != nil {
		t.Fatal(err)
	}
	prev2, err := os.ReadFile(path + ".prev")
	if err != nil {
		t.Fatal(err)
	}
	if string(prev2) != "line-two-triggers-rotate\n" {
		t.Fatalf("second rotation did not overwrite .prev: %q", prev2)
	}
}

func TestRotatingWriterRejectsSymlinks(t *testing.T) {
	dir := t.TempDir()
	realFile := filepath.Join(dir, "real.log")
	if err := os.WriteFile(realFile, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}

	linkPath := filepath.Join(dir, "app.log")
	if err := os.Symlink(realFile, linkPath); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("symlink creation unavailable on this Windows environment: %v", err)
		}
		t.Fatal(err)
	}

	w := NewRotatingWriter(linkPath, 100)
	if _, err := w.Write([]byte("attempt\n")); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("expected symlink rejection, got %v", err)
	}

	regularPath := filepath.Join(dir, "regular.log")
	if err := os.WriteFile(regularPath, bytes.Repeat([]byte("x"), 50), 0o600); err != nil {
		t.Fatal(err)
	}
	prevLink := regularPath + ".prev"
	if err := os.Symlink(realFile, prevLink); err != nil {
		t.Fatal(err)
	}
	w2 := NewRotatingWriter(regularPath, 10)
	if _, err := w2.Write([]byte("new\n")); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("expected .prev symlink rejection, got %v", err)
	}
}

func TestPruneLogDirKeepsNewest(t *testing.T) {
	dir := t.TempDir()
	base := time.Now().Add(-time.Hour)
	for i := 0; i < 25; i++ {
		name := fmt.Sprintf("cand-%02d.log", i)
		full := filepath.Join(dir, name)
		if err := os.WriteFile(full, []byte("log"), 0o600); err != nil {
			t.Fatal(err)
		}
		ts := base.Add(time.Duration(i) * time.Minute)
		if err := os.Chtimes(full, ts, ts); err != nil {
			t.Fatal(err)
		}
	}
	keepNote := filepath.Join(dir, "readme.txt")
	if err := os.WriteFile(keepNote, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := PruneLogDir(dir, 20); err != nil {
		t.Fatalf("PruneLogDir() error = %v", err)
	}
	for i := 0; i < 5; i++ {
		old := filepath.Join(dir, fmt.Sprintf("cand-%02d.log", i))
		if _, err := os.Stat(old); !os.IsNotExist(err) {
			t.Fatalf("expected old log %s to be deleted", old)
		}
	}
	for i := 5; i < 25; i++ {
		kept := filepath.Join(dir, fmt.Sprintf("cand-%02d.log", i))
		if _, err := os.Stat(kept); err != nil {
			t.Fatalf("expected recent log %s to remain: %v", kept, err)
		}
	}
	if _, err := os.Stat(keepNote); err != nil {
		t.Fatalf("non-.log file should remain: %v", err)
	}
}

func TestUnifiedOneMiBLogLimits(t *testing.T) {
	if AppLogLimit != 1<<20 {
		t.Fatalf("AppLogLimit = %d, want 1 MiB", AppLogLimit)
	}
	if SnifferLogLimit != 1<<20 {
		t.Fatalf("SnifferLogLimit = %d, want 1 MiB", SnifferLogLimit)
	}
	if MaxFFmpegLogs != 20 {
		t.Fatalf("MaxFFmpegLogs = %d, want 20", MaxFFmpegLogs)
	}
}
