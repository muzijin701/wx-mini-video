package system

import (
	"math"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func Signals() []os.Signal {
	return []os.Signal{os.Interrupt}
}

func SetSysProcAttrForDaemon() *syscall.SysProcAttr {
	return nil
}

func TerminateProcess(pid int) error {
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	defer process.Release()
	return process.Kill()
}

func IsProcessRunning(pid int) bool {
	if pid <= 0 || uint64(pid) > math.MaxUint32 {
		return false
	}
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(snapshot)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err := windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		if entry.ProcessID == uint32(pid) {
			return true
		}
	}
	return false
}
