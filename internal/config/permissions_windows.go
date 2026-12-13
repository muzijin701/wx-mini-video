//go:build windows

package config

import "os"

// HardenPermissions returns a security reminder on Windows when the data directory
// resides outside the current user's home directory. General files rely on Windows
// user profile isolation; root CA ACL tightening is handled by internal/certificate.
func (c *Config) HardenPermissions() (string, error) {
	if c == nil || c.DataDir == "" {
		return "", nil
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", nil
	}
	return OutsideHomeWarning(c.DataDir, home), nil
}
