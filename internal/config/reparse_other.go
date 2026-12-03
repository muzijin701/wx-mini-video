//go:build !windows

package config

import "os"

func isReparsePoint(os.FileInfo) bool {
	return false
}
