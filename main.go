package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/muzijin701/wx-mini-video/internal/app"
	"github.com/muzijin701/wx-mini-video/internal/certificate"
	"github.com/muzijin701/wx-mini-video/internal/config"
	"github.com/muzijin701/wx-mini-video/internal/system"
	"github.com/muzijin701/wx-mini-video/internal/tui"
)

var AppVer = "v1.0.0"

func main() {
	if handled, err := certificate.RunHelper(os.Args[1:]); handled {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			system.ShowStartupError(err)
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
	if wantsDebug(os.Args[1:]) {
		// Windows Terminal 转发启动参数，嗅探器通过环境变量启用诊断日志。
		_ = os.Setenv("WX_MINI_VIDEO_DEBUG", "1")
	}
	cfg, err := config.New()
	if err != nil {
		system.ShowStartupError(fmt.Errorf("初始化数据目录失败: %w", err))
		os.Exit(1)
	}
	if err := cfg.LoadOrCreate(); err != nil {
		system.ShowStartupError(fmt.Errorf("加载配置失败: %w", err))
		os.Exit(1)
	}
	runtime := app.NewRuntime(cfg)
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

func wantsDebug(args []string) bool {
	for _, arg := range args {
		switch arg {
		case "--debug", "-debug":
			return true
		}
	}
	return false
}
