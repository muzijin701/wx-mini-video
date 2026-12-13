package system

import (
	"path/filepath"
	"strings"
)

// TerminalChildArg marks a process already relaunched into Windows Terminal.
const TerminalChildArg = "--wx-mini-video-terminal"

// NormalizeDataDirArgs resolves any relative `--data-dir` path against cwd so
// terminal handoffs preserve the caller's working directory as the relative base.
func NormalizeDataDirArgs(args []string, cwd string) []string {
	if len(args) == 0 {
		return nil
	}
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--data-dir" && i+1 < len(args):
			out = append(out, arg, resolveDataDirArg(args[i+1], cwd))
			i++
		case strings.HasPrefix(arg, "--data-dir="):
			val := strings.TrimPrefix(arg, "--data-dir=")
			out = append(out, "--data-dir="+resolveDataDirArg(val, cwd))
		default:
			out = append(out, arg)
		}
	}
	return out
}

func resolveDataDirArg(value, cwd string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" || filepath.IsAbs(trimmed) || strings.TrimSpace(cwd) == "" {
		return value
	}
	joined := filepath.Join(cwd, trimmed)
	if abs, err := filepath.Abs(joined); err == nil {
		return filepath.Clean(abs)
	}
	return filepath.Clean(joined)
}
