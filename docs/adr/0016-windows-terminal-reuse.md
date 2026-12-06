# Windows 命令行启动复用当前终端，仅双击传统控制台时转交 Windows Terminal

[English](0016-windows-terminal-reuse.en.md)

状态：已实施（2026-12-02）。修订 [ADR 0004](0004-windows-terminal-startup.md) 与 [ADR 0009](0009-user-scoped-windows-runtime.md) 中 Windows 终端自动重启的触发边界。

## 背景

[ADR 0004](0004-windows-terminal-startup.md) 最初为规避传统控制台（`conhost.exe`）中文缺字并执行整体提权，在 `PrepareConsole` 中仅以环境变量 `WT_SESSION != ""` 判断是否处于 Windows Terminal；[ADR 0009](0009-user-scoped-windows-runtime.md) 取消了整体提权，但保留了该判断逻辑。

这导致用户在 VS Code / IDE 内置终端、普通 PowerShell / cmd、WezTerm、Alacritty 等非 Windows Terminal 环境中通过命令（如 `wx-mini-video` 或 `wxmv`）启动时，程序仍会强行调用 `wt.exe -w new new-tab` 弹出一个默认固定尺寸的新窗口，既无法复用当前终端，也丢失了当前窗口尺寸。

## 决策

- **命令行启动一律复用当前终端**：在任何已有交互终端或 Shell 中运行命令启动时，`PrepareConsole` 直接返回并原地启动 TUI，复用当前终端窗口并自适应当前窗口尺寸（不再强行另起新窗口）。
- **精确识别双击落入传统控制台**：结合 Win32 `GetConsoleProcessList`（资源管理器双击独占新建控制台时进程数为 1，Shell 启动通常大于 1）与常见现代终端环境变量（`WT_SESSION`、`TERM_PROGRAM`、`ConEmuPID`、`WEZTERM_EXECUTABLE`、`ALACRITTY_WINDOW_ID`、`TERMINAL_EMULATOR` 等），**仅当确认进程独占传统 `conhost.exe` 且未运行在已知现代终端中时**，才尝试转交 Windows Terminal。
- **双击转交保留独立新窗**：触发转交时保留 `wt.exe -w new new-tab`，打开独立 Windows Terminal 窗口以免抢占用户正在使用的其他窗口；窗口尺寸跟随用户自身的 Windows Terminal 默认配置，程序不干预窗口大小。未检测到 `wt.exe` 时保持当前控制台继续运行。
- **macOS 维持既有行为**：在终端中运行通过 `isatty` 直接复用当前终端与尺寸，仅双击 `.app` 且无交互终端时拉起 `Terminal.app`。

## 备选方案

- **彻底移除自动拉起 `wt.exe` 逻辑**：实现最简，但未更改 Windows 11 默认终端设置的普通用户从资源管理器双击 `.exe` 仍会落入 `conhost.exe` 并遭遇中文缺字；保留该窄场景自动转交收益更高。
- **双击转交改用 `-w 0 new-tab` 复用已有 Windows Terminal 窗口**：双击启动独立桌面工具时直接插入用户现有工作标签页易造成干扰，且命令行启动场景已不再走转交分支，故保留 `-w new`。

## 后果

- 通过 Scoop、一键安装脚本等安装并在任意终端中执行 `wx-mini-video` 或 `wxmv` 时，程序直接在当前终端内按现有窗口大小渲染 TUI。
- `internal/system/console_windows.go` 及其测试需补充 `GetConsoleProcessList` 与现代终端环境变量判定逻辑；配合 [ADR 0015](0015-two-dir-layout-config-json-and-bounded-logs.md) 移除 `WX_MINI_VIDEO_CONFIG` 后，终端重启的参数转发也可相应简化。
