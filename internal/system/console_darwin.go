package system

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/mattn/go-isatty"
)

func PrepareConsole() (bool, error) {
	if isatty.IsTerminal(os.Stdin.Fd()) {
		return false, nil
	}
	if os.Getenv("WX_MINI_VIDEO_MAC_TUI") != "" {
		return false, fmt.Errorf("未取得交互终端，请从 Terminal 打开程序")
	}
	exe, err := os.Executable()
	if err != nil {
		return false, err
	}
	if strings.Contains(exe, "/AppTranslocation/") {
		return false, fmt.Errorf("macOS 首次运行保护将应用放在临时隔离目录中，无法定位随包 ffmpeg 目录。请在 Finder 中将 wx-mini-video.app 拖出解压目录，再拖回该目录并重新双击")
	}
	cwd, err := os.Getwd()
	if err != nil {
		cwd = ""
	}
	forwarded := NormalizeDataDirArgs(os.Args[1:], cwd)
	root := macBundleDirectory(exe)
	command := "cd " + ShellQuote(root) + " && /usr/bin/env WX_MINI_VIDEO_MAC_TUI=1 " + ShellQuote(exe)
	for _, arg := range forwarded {
		command += " " + ShellQuote(arg)
	}
	_, err = RunMacCommand("/usr/bin/osascript", "-e", "on run argv\n tell application \"Terminal\"\n activate\n do script (item 1 of argv)\n end tell\nend run", "--", command)
	if err != nil {
		return false, fmt.Errorf("打开 Terminal 失败，请在系统提示中允许本应用控制 Terminal: %w", err)
	}
	return true, nil
}

func macBundleDirectory(exe string) string {
	dir := filepath.Dir(exe)
	if filepath.Base(dir) == "MacOS" && filepath.Base(filepath.Dir(dir)) == "Contents" && strings.HasSuffix(filepath.Base(filepath.Dir(filepath.Dir(dir))), ".app") {
		return filepath.Dir(filepath.Dir(filepath.Dir(dir)))
	}
	return dir
}

func ShowStartupError(err error) {
	fmt.Fprintln(os.Stderr, err)
	_, _ = RunMacCommand("/usr/bin/osascript", "-e", "on run argv\n display dialog (item 1 of argv) with title \"wx-mini-video\" buttons {\"好\"} default button 1 with icon stop\nend run", "--", err.Error())
}
