//go:build darwin

package system

import (
	"os"
	"syscall"
)

// Signals returns the shutdown signals delivered by the host platform.
func Signals() []os.Signal {
	return signals()
}

// SetSysProcAttrForDaemon returns the platform's child-process attributes.
func SetSysProcAttrForDaemon() *syscall.SysProcAttr {
	return set_sys_proc_attr_for_daemon()
}

func IsProcessRunning(pid int) bool {
	return is_process_running(pid)
}

func TerminateProcess(pid int) error {
	return terminate_process(pid)
}
