package system

import "os/exec"

// RunCommand runs an executable synchronously with the supplied arguments.
func RunCommand(name string, args ...string) error {
	return exec.Command(name, args...).Run()
}
