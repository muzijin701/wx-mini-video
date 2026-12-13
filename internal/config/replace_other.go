//go:build !windows

package config

import "os"

func replaceWithRetry(src, dst string) error {
	return os.Rename(src, dst)
}
