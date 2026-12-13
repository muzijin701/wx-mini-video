package system

import "errors"

// ErrAlreadyRunning is returned when another wx-mini-video instance is already
// active for the current OS user.
var ErrAlreadyRunning = errors.New("wx-mini-video 已在运行，请切换到已打开的窗口，或先退出原实例后再启动")

// InstanceLock represents an OS-managed per-user single-instance lock.
// The OS releases the lock automatically on process exit or crash.
type InstanceLock interface {
	Release() error
}
