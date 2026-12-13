package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/muzijin701/wx-mini-video/internal/app"
	"github.com/muzijin701/wx-mini-video/internal/certificate"
	"github.com/muzijin701/wx-mini-video/internal/config"
	"github.com/muzijin701/wx-mini-video/internal/logging"
	"github.com/muzijin701/wx-mini-video/internal/system"
	"github.com/muzijin701/wx-mini-video/internal/tui"
)

var AppVer = "v2.0.0"

type cliOptions struct {
	Help    bool
	Version bool
	Paths   bool
	DataDir string
	Debug   bool
}

func appVersionDisplay() string {
	return strings.TrimPrefix(strings.TrimSpace(AppVer), "v")
}

func parseCLIArgs(args []string) (cliOptions, error) {
	var opts cliOptions
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			opts.Help = true
		case arg == "-v" || arg == "--version":
			opts.Version = true
		case arg == "--paths":
			opts.Paths = true
		case arg == "--debug" || arg == "-debug":
			opts.Debug = true
		case arg == system.TerminalChildArg:
			// Internal flag used after Windows Terminal handoff.
		case arg == "--data-dir":
			if i+1 >= len(args) || strings.TrimSpace(args[i+1]) == "" {
				return opts, fmt.Errorf("--data-dir 需要指定目录路径（运行 --help 查看可用选项）")
			}
			opts.DataDir = args[i+1]
			i++
		case strings.HasPrefix(arg, "--data-dir="):
			val := strings.TrimPrefix(arg, "--data-dir=")
			if strings.TrimSpace(val) == "" {
				return opts, fmt.Errorf("--data-dir 需要指定目录路径（运行 --help 查看可用选项）")
			}
			opts.DataDir = val
		default:
			return opts, fmt.Errorf("未知参数: %s（运行 --help 查看可用选项）", arg)
		}
	}
	return opts, nil
}

func runReadOnlyQuery(opts cliOptions, stdout io.Writer, exePath, cwd, homeDir string) (bool, error) {
	if opts.Help {
		fmt.Fprintf(stdout, `wx-mini-video %s — 微信小程序媒体嗅探与下载器

用法:
  wx-mini-video [选项]
  wxmv [选项]

选项:
  -h, --help             显示使用方法和可用选项后退出
  -v, --version          显示软件名称和版本号后退出
      --paths            显示程序目录、数据目录、配置文件、日志与下载目录位置后退出
      --data-dir <路径>  指定本次运行的数据目录（默认 ~/.wx-mini-video）
      --debug            启用嗅探调试日志（logs/sniffer.jsonl）
`, appVersionDisplay())
		return true, nil
	}
	if opts.Version {
		fmt.Fprintf(stdout, "wx-mini-video %s\n", appVersionDisplay())
		return true, nil
	}
	if opts.Paths {
		dataDir, err := config.ResolveDataDirPath(opts.DataDir, cwd, homeDir)
		if err != nil {
			return true, err
		}
		programDir := config.ProgramDir(exePath)
		configPath := filepath.Join(dataDir, config.ConfigFileName)
		logsDir := filepath.Join(dataDir, "logs")
		appLogPath := filepath.Join(logsDir, logging.AppLogFileName)
		snifferLogPath := filepath.Join(logsDir, logging.SnifferLogFileName)
		ffmpegLogsDir := filepath.Join(logsDir, "ffmpeg")
		downloadDir, reason := config.InspectDownloadDirReadOnly(dataDir)
		downloadDisplay := downloadDir
		if reason != "" {
			downloadDisplay = reason
		}
		fmt.Fprintf(stdout, "程序目录: %s\n", programDir)
		fmt.Fprintf(stdout, "数据目录: %s\n", dataDir)
		fmt.Fprintf(stdout, "配置文件: %s\n", configPath)
		fmt.Fprintf(stdout, "运行日志: %s\n", appLogPath)
		fmt.Fprintf(stdout, "嗅探日志: %s\n", snifferLogPath)
		fmt.Fprintf(stdout, "FFmpeg 日志目录: %s\n", ffmpegLogsDir)
		fmt.Fprintf(stdout, "下载目录: %s\n", downloadDisplay)
		return true, nil
	}
	return false, nil
}

func main() {
	if handled, err := certificate.RunHelper(os.Args[1:]); handled {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			system.ShowStartupError(err)
			os.Exit(1)
		}
		return
	}

	opts, err := parseCLIArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	if opts.Help || opts.Version || opts.Paths {
		exe, _ := os.Executable()
		cwd, _ := os.Getwd()
		home, _ := os.UserHomeDir()
		if _, err := runReadOnlyQuery(opts, os.Stdout, exe, cwd, home); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	relaunched, err := system.PrepareConsole()
	if err != nil {
		system.ShowStartupError(err)
		os.Exit(1)
	}
	if relaunched {
		return
	}

	instanceLock, err := system.AcquireInstanceLock()
	if err != nil {
		system.ShowStartupError(err)
		os.Exit(1)
	}
	defer func() { _ = instanceLock.Release() }()

	if opts.Debug {
		// Windows Terminal 转发启动参数，嗅探器通过环境变量启用诊断日志。
		_ = os.Setenv("WX_MINI_VIDEO_DEBUG", "1")
	}

	cfg, err := config.New(opts.DataDir)
	if err != nil {
		system.ShowStartupError(fmt.Errorf("初始化数据目录失败: %w", err))
		os.Exit(1)
	}
	if err := cfg.LoadOrCreate(); err != nil {
		system.ShowStartupError(fmt.Errorf("加载配置失败: %w", err))
		os.Exit(1)
	}
	permWarn, err := cfg.HardenPermissions()
	if err != nil {
		system.ShowStartupError(fmt.Errorf("设置数据目录权限失败: %w", err))
		os.Exit(1)
	}

	runtime := app.NewRuntime(cfg)
	if permWarn != "" {
		runtime.DataDirWarning = permWarn
		runtime.LogApp(permWarn)
	}
	defer func() {
		if err := errors.Join(runtime.Stop(), runtime.Close()); err != nil {
			system.ShowStartupError(fmt.Errorf("恢复系统代理或关闭代理失败: %w", err))
		}
	}()
	if err := tui.Run(runtime); err != nil {
		system.ShowStartupError(errors.Join(err, runtime.Stop(), runtime.Close()))
		os.Exit(1)
	}
}
