package system

import (
	"fmt"
	"os/exec"
	"runtime"
)

// Open hands a path or URL to the desktop and returns once the launcher starts.
func Open(path string) error {
	var launcher string
	switch runtime.GOOS {
	case "windows":
		launcher = "explorer"
	case "darwin":
		launcher = "open"
	case "linux":
		launcher = "xdg-open"
	default:
		return fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}

	command := exec.Command(launcher, path)
	if err := command.Start(); err != nil {
		return err
	}
	go func() { _ = command.Wait() }()
	return nil
}
