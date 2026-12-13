//go:build !windows

package logging

import "os"

func isReparsePoint(os.FileInfo) bool {
	return false
}
