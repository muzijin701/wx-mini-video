//go:build !windows

package system

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/sys/unix"
)

type unixInstanceLock struct {
	mu   sync.Mutex
	file *os.File
}

// AcquireInstanceLock acquires a per-user non-blocking flock inside os.TempDir(),
// never touching `~/.wx-mini-video/`.
func AcquireInstanceLock() (InstanceLock, error) {
	lockPath := filepath.Join(os.TempDir(), fmt.Sprintf("wx-mini-video-%d.lock", os.Getuid()))
	return acquireFileInstanceLock(lockPath)
}

func acquireFileInstanceLock(lockPath string) (InstanceLock, error) {
	if info, err := os.Lstat(lockPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("拒绝使用非常规或符号链接单实例锁文件: %s", lockPath)
		}
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("检查单实例锁文件失败: %w", err)
	}

	file, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR|unix.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, fmt.Errorf("打开单实例锁文件失败: %w", err)
	}
	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = file.Close()
		if errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EAGAIN) {
			return nil, ErrAlreadyRunning
		}
		return nil, fmt.Errorf("获取单实例文件锁失败: %w", err)
	}
	return &unixInstanceLock{file: file}, nil
}

func (l *unixInstanceLock) Release() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file == nil {
		return nil
	}
	unlockErr := unix.Flock(int(l.file.Fd()), unix.LOCK_UN)
	closeErr := l.file.Close()
	l.file = nil
	return errors.Join(unlockErr, closeErr)
}
