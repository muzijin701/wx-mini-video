package system

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func TestNormalizeDataDirArgsResolvesRelativeAgainstCWD(t *testing.T) {
	cwd := filepath.Join(t.TempDir(), "work dir")
	abs := filepath.Join(t.TempDir(), "already-abs")
	got := NormalizeDataDirArgs([]string{
		"--debug",
		"--data-dir", "./sub/data",
		"--data-dir=other",
		"--data-dir", abs,
	}, cwd)
	want := []string{
		"--debug",
		"--data-dir", filepath.Join(cwd, "sub", "data"),
		"--data-dir=" + filepath.Join(cwd, "other"),
		"--data-dir", abs,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("NormalizeDataDirArgs() = %#v, want %#v", got, want)
	}
}

func TestInstanceLockBlocksSecondAcquireUntilReleased(t *testing.T) {
	lock, acquireSecond := testAcquirePair(t)
	if _, err := acquireSecond(); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("second acquire = %v, want ErrAlreadyRunning", err)
	}
	if err := lock.Release(); err != nil {
		t.Fatalf("Release() error = %v", err)
	}
	// Release must be idempotent.
	if err := lock.Release(); err != nil {
		t.Fatalf("second Release() error = %v", err)
	}
	lock2, err := acquireSecond()
	if err != nil {
		t.Fatalf("re-acquire after release error = %v", err)
	}
	if err := lock2.Release(); err != nil {
		t.Fatalf("Release(lock2) error = %v", err)
	}
}

func TestInstanceLockBlocksSecondProcessAcrossDifferentDataDirs(t *testing.T) {
	// Hold lock in parent process, spawn child helper that tries to acquire the same lock.
	token := fmt.Sprintf("wx-mini-video-test-%d", os.Getpid())
	lock, envKey, envVal := acquireTestLockForSubprocess(t, token)
	defer func() { _ = lock.Release() }()

	cmd := exec.Command(os.Args[0], "-test.run=^TestInstanceLockSubprocessHelper$")
	cmd.Env = append(os.Environ(), envKey+"="+envVal)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("subprocess unexpectedly acquired lock while parent held it: %s", out)
	}
	if !containsAlreadyRunning(string(out)) {
		t.Fatalf("subprocess failed with unexpected error: %v\n%s", err, out)
	}
}

func TestInstanceLockSubprocessHelper(t *testing.T) {
	if name := os.Getenv("WXMV_TEST_MUTEX"); name != "" {
		lock, err := acquireSubprocessLock(name)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(42)
		}
		_ = lock.Release()
		os.Exit(0)
	}
	if path := os.Getenv("WXMV_TEST_LOCKFILE"); path != "" {
		lock, err := acquireSubprocessLock(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(42)
		}
		_ = lock.Release()
		os.Exit(0)
	}
}

func containsAlreadyRunning(s string) bool {
	return len(s) > 0 && (runtime.GOOS != "" && (s == ErrAlreadyRunning.Error() || containsSubstring(s, "已在运行")))
}

func containsSubstring(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
