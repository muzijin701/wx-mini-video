//go:build windows

package system

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const terminalChildArg = TerminalChildArg

var (
	kernel32DLL               = windows.NewLazySystemDLL("kernel32.dll")
	procGetConsoleProcessList = kernel32DLL.NewProc("GetConsoleProcessList")
)

type consoleEnvironment struct {
	executable, directory string
	inModernTerminal      bool
	consoleProcessCount   int
	findTerminal          func() (string, error)
	launch                func(executable string, args []string, directory string) error
}

// PrepareConsole 复用一切已有交互终端与窗口尺寸；仅当用户双击 .exe 且落入独占传统 conhost.exe 时，
// 才转交 Windows Terminal。主程序始终以当前用户运行；证书安装/旧证书清理按需单独请求 UAC。
func PrepareConsole() (bool, error) {
	executable, err := os.Executable()
	if err != nil {
		return false, err
	}
	directory, err := os.Getwd()
	if err != nil {
		return false, err
	}
	return prepareConsole(consoleEnvironment{
		executable:          executable,
		directory:           directory,
		inModernTerminal:    hasModernTerminalEnv(os.Getenv),
		consoleProcessCount: consoleProcessCount(),
		findTerminal: func() (string, error) {
			return exec.LookPath("wt.exe")
		},
		launch: launchConsole,
	}, os.Args[1:])
}

func hasModernTerminalEnv(getenv func(string) string) bool {
	for _, name := range []string{
		"WT_SESSION",
		"TERM_PROGRAM",
		"ConEmuPID",
		"WEZTERM_EXECUTABLE",
		"ALACRITTY_WINDOW_ID",
		"TERMINAL_EMULATOR",
		"KITTY_WINDOW_ID",
		"VSCODE_PID",
		"VSCODE_IPC_HOOK_CLI",
	} {
		if strings.TrimSpace(getenv(name)) != "" {
			return true
		}
	}
	return false
}

func consoleProcessCount() int {
	var pids [4]uint32
	r1, _, _ := procGetConsoleProcessList.Call(uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	return int(r1)
}

func prepareConsole(env consoleEnvironment, args []string) (bool, error) {
	terminalChild := false
	forwarded := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == terminalChildArg {
			terminalChild = true
			continue
		}
		forwarded = append(forwarded, arg)
	}
	if terminalChild || env.inModernTerminal || env.consoleProcessCount != 1 {
		return false, nil
	}
	terminal, err := env.findTerminal()
	if err != nil {
		return false, nil
	}
	forwarded = NormalizeDataDirArgs(forwarded, env.directory)
	terminalArgs := []string{"-w", "new", "new-tab", "-d", env.directory, env.executable, terminalChildArg}
	terminalArgs = append(terminalArgs, forwarded...)
	// wt treats unescaped semicolons as separators between terminal commands.
	for i := range terminalArgs {
		terminalArgs[i] = strings.ReplaceAll(terminalArgs[i], ";", `\;`)
	}
	if err := env.launch(terminal, terminalArgs, env.directory); err != nil {
		return false, fmt.Errorf("Windows Terminal 启动失败，请在当前控制台或 Windows Terminal 中手动运行程序: %w", err)
	}
	return true, nil
}

func launchConsole(executable string, args []string, directory string) error {
	cmd := exec.Command(executable, args...)
	cmd.Dir = directory
	return cmd.Run()
}

func ShowStartupError(err error) {
	text, _ := windows.UTF16PtrFromString(err.Error())
	caption, _ := windows.UTF16PtrFromString("wx-mini-video")
	_, _ = windows.MessageBox(0, text, caption, windows.MB_OK|windows.MB_ICONERROR|windows.MB_SETFOREGROUND)
}
