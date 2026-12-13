//go:build windows

package system

import (
	"errors"
	"fmt"
	"sync"

	"golang.org/x/sys/windows"
)

const windowsInstanceMutexName = `Local\wx-mini-video-instance`

type windowsInstanceLock struct {
	mu     sync.Mutex
	handle windows.Handle
}

// AcquireInstanceLock acquires a per-user Windows named mutex without creating files.
func AcquireInstanceLock() (InstanceLock, error) {
	return acquireNamedInstanceLock(windowsInstanceMutexName)
}

func acquireNamedInstanceLock(name string) (InstanceLock, error) {
	namePtr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, fmt.Errorf("构造实例锁名称失败: %w", err)
	}
	handle, err := windows.CreateMutex(nil, false, namePtr)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		if handle != 0 {
			_ = windows.CloseHandle(handle)
		}
		return nil, ErrAlreadyRunning
	}
	if err != nil {
		if handle != 0 {
			_ = windows.CloseHandle(handle)
		}
		return nil, fmt.Errorf("获取单实例互斥锁失败: %w", err)
	}
	return &windowsInstanceLock{handle: handle}, nil
}

func (l *windowsInstanceLock) Release() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.handle == 0 {
		return nil
	}
	err := windows.CloseHandle(l.handle)
	l.handle = 0
	return err
}
