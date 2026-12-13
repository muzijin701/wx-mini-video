//go:build windows

package logging

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

func TestRotatingWriterRejectsJunctionLogDir(t *testing.T) {
	target := t.TempDir()
	junction := filepath.Join(t.TempDir(), "logs")
	if output, err := exec.Command("cmd", "/c", "mklink", "/J", junction, target).CombinedOutput(); err != nil {
		t.Fatalf("could not create junction: %v\n%s", err, output)
	}
	t.Cleanup(func() { _ = os.Remove(junction) })

	w := NewRotatingWriter(filepath.Join(junction, "app.log"), 1024)
	if _, err := w.Write([]byte("line\n")); err == nil || !strings.Contains(err.Error(), "reparse") {
		t.Fatalf("expected junction rejection, got %v", err)
	}
}

func TestRotatingWriterRetriesTransientSharingViolationOnRotate(t *testing.T) {
	orig := renameLogFile
	t.Cleanup(func() { renameLogFile = orig })

	dir := t.TempDir()
	path := filepath.Join(dir, "app.log")
	w := NewRotatingWriter(path, 10)
	t.Cleanup(func() { _ = w.Close() })

	if _, err := w.Write([]byte("12345678\n")); err != nil {
		t.Fatal(err)
	}
	attempts := 0
	renameLogFile = func(oldpath, newpath string) error {
		attempts++
		if attempts < 3 {
			return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: windows.ERROR_SHARING_VIOLATION}
		}
		return os.Rename(oldpath, newpath)
	}
	if _, err := w.Write([]byte("second-line\n")); err != nil {
		t.Fatalf("Write(rotate) error = %v", err)
	}
	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3", attempts)
	}
}
