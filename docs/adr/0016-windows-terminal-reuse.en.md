# Reuse Current Terminal on Windows CLI Launch and Hand Off to Windows Terminal Only on Legacy Console Double-Click

[简体中文](0016-windows-terminal-reuse.md)

Status: Implemented (2026-12-02). Amends the Windows Terminal automatic relaunch trigger boundary in [ADR 0004](0004-windows-terminal-startup.en.md) and [ADR 0009](0009-user-scoped-windows-runtime.en.md).

## Context

[ADR 0004](0004-windows-terminal-startup.en.md) initially avoided missing Chinese glyphs in legacy `conhost.exe` (and performed full elevation) by checking only `WT_SESSION != ""` inside `PrepareConsole`. [ADR 0009](0009-user-scoped-windows-runtime.en.md) removed full elevation but kept that check.

As a result, launching `wx-mini-video` or `wxmv` from VS Code/IDE integrated terminals, PowerShell, `cmd`, WezTerm, or Alacritty forcibly spawned a brand-new fixed-size `wt.exe -w new new-tab` window, breaking terminal reuse and discarding the user's current window dimensions.

## Decision

- **Always reuse the current terminal on CLI launch**: When invoked from any existing interactive terminal or shell, `PrepareConsole` returns immediately and runs the TUI in place, adapting to the current window size without spawning a new window.
- **Accurately detect double-click into legacy `conhost.exe`**: Combine Win32 `GetConsoleProcessList` (process count is 1 when Explorer double-click allocates a dedicated console, vs >1 when launched from a shell) with known modern terminal environment variables (`WT_SESSION`, `TERM_PROGRAM`, `ConEmuPID`, `WEZTERM_EXECUTABLE`, `ALACRITTY_WINDOW_ID`, `TERMINAL_EMULATOR`, etc.). Hand off to Windows Terminal **only when the process exclusively owns a legacy `conhost.exe` console outside any known modern terminal**.
- **Keep a standalone new window on double-click handoff**: Preserve `wt.exe -w new new-tab` when handing off so double-clicking does not hijack an unrelated existing window, letting the user's Windows Terminal default size apply. If `wt.exe` is unavailable, continue running in the current console.
- **Keep macOS behavior unchanged**: Reuse the active terminal and dimensions when `isatty` is true; spawn `Terminal.app` only when double-clicking `.app` without an interactive TTY.

## Alternatives Considered

- **Remove `wt.exe` auto-handoff completely**: Simplest, but users on Windows 11 with default legacy console settings who double-click `.exe` in Explorer would still hit `conhost.exe` missing Chinese glyphs; keeping the narrow double-click handoff gives better UX.
- **Use `-w 0 new-tab` to attach to an existing Windows Terminal window**: Injecting a standalone double-clicked desktop tool into an active terminal session is disruptive, and CLI launches no longer hit the handoff branch anyway.

## Consequences

- Running `wx-mini-video` or `wxmv` (via Scoop, install scripts, or manually) inside any terminal renders the TUI directly inside that terminal at its current size.
- `internal/system/console_windows.go` and its tests add `GetConsoleProcessList` and modern-terminal env detection; combined with removing `WX_MINI_VIDEO_CONFIG` in [ADR 0015](0015-two-dir-layout-config-json-and-bounded-logs.en.md), relaunch argument forwarding simplifies accordingly.
