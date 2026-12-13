//go:build !windows

package logging

import "os"

func replaceWithRetry(src, dst string) error {
	return os.Rename(src, dst)
}
