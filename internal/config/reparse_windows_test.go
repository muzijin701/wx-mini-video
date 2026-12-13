//go:build windows

package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

func TestResolveDataDirRejectsJunctions(t *testing.T) {
	testResolveDataDirRejectsLinks(t, func(t *testing.T, target, link string) {
		if output, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
			t.Fatalf("could not create junction: %v\n%s", err, output)
		}
		t.Cleanup(func() {
			if err := os.Remove(link); err != nil {
				t.Errorf("could not remove junction: %v", err)
			}
		})
		if !isUnsafeLink(link) {
			t.Fatal("junction should be unsafe")
		}
	})
}

func TestReplaceWithRetryRecoversFromTransientSharingViolation(t *testing.T) {
	orig := renameFile
	t.Cleanup(func() { renameFile = orig })

	dir := t.TempDir()
	src := filepath.Join(dir, "tmp.json")
	dst := filepath.Join(dir, "config.json")
	if err := os.WriteFile(src, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	attempts := 0
	renameFile = func(oldpath, newpath string) error {
		attempts++
		if attempts < 3 {
			return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: windows.ERROR_SHARING_VIOLATION}
		}
		return os.Rename(oldpath, newpath)
	}
	if err := replaceWithRetry(src, dst); err != nil {
		t.Fatalf("replaceWithRetry() error = %v", err)
	}
	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3", attempts)
	}
	got, err := os.ReadFile(dst)
	if err != nil || string(got) != "new" {
		t.Fatalf("dst = %q, err = %v", got, err)
	}
}
