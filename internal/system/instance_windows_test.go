//go:build windows

package system

import (
	"fmt"
	"os"
	"testing"
)

func testAcquirePair(t *testing.T) (InstanceLock, func() (InstanceLock, error)) {
	t.Helper()
	name := fmt.Sprintf(`Local\wx-mini-video-test-%d-%s`, os.Getpid(), t.Name())
	lock, err := acquireNamedInstanceLock(name)
	if err != nil {
		t.Fatalf("acquireNamedInstanceLock() error = %v", err)
	}
	t.Cleanup(func() { _ = lock.Release() })
	return lock, func() (InstanceLock, error) {
		return acquireNamedInstanceLock(name)
	}
}

func acquireTestLockForSubprocess(t *testing.T, token string) (InstanceLock, string, string) {
	t.Helper()
	name := `Local\` + token
	lock, err := acquireNamedInstanceLock(name)
	if err != nil {
		t.Fatalf("acquireNamedInstanceLock() error = %v", err)
	}
	return lock, "WXMV_TEST_MUTEX", name
}

func acquireSubprocessLock(target string) (InstanceLock, error) {
	return acquireNamedInstanceLock(target)
}
