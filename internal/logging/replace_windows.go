//go:build windows

package logging

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

var renameLogFile = os.Rename

func replaceWithRetry(src, dst string) error {
	var err error
	delay := 20 * time.Millisecond
	for attempt := 0; attempt < 5; attempt++ {
		err = renameLogFile(src, dst)
		if err == nil || !isTransientWindowsRenameError(err) {
			return err
		}
		time.Sleep(delay)
		delay *= 2
	}
	return err
}

func isTransientWindowsRenameError(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION) ||
		errors.Is(err, windows.ERROR_LOCK_VIOLATION) ||
		errors.Is(err, windows.ERROR_ACCESS_DENIED)
}
