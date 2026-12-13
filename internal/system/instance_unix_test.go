//go:build !windows

package system

import (
	"path/filepath"
	"testing"
)

func testAcquirePair(t *testing.T) (InstanceLock, func() (InstanceLock, error)) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "instance.lock")
	lock, err := acquireFileInstanceLock(path)
	if err != nil {
		t.Fatalf("acquireFileInstanceLock() error = %v", err)
	}
	t.Cleanup(func() { _ = lock.Release() })
	return lock, func() (InstanceLock, error) {
		return acquireFileInstanceLock(path)
	}
}

func acquireTestLockForSubprocess(t *testing.T, token string) (InstanceLock, string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), token+".lock")
	lock, err := acquireFileInstanceLock(path)
	if err != nil {
		t.Fatalf("acquireFileInstanceLock() error = %v", err)
	}
	return lock, "WXMV_TEST_LOCKFILE", path
}

func acquireSubprocessLock(target string) (InstanceLock, error) {
	return acquireFileInstanceLock(target)
}
