# Prefer Windows Terminal and Request Administrator Privileges on Windows Startup

[简体中文](0004-windows-terminal-startup.md)

Status: Amended by [ADR 0009](0009-user-scoped-windows-runtime.en.md) (2026-10-25): Windows Terminal preference is retained, while whole-process elevation is removed. Trigger boundaries were further amended by [ADR 0016](0016-windows-terminal-reuse.en.md) (2026-12-02): CLI launches reuse the current terminal, handing off to Windows Terminal only when double-clicked into legacy `conhost.exe`. The original decision context is preserved below.

The user confirmed that the same binary suffers missing Chinese glyphs in the legacy console while rendering properly in Windows Terminal. To keep a single-binary portable archive, the startup entrypoint selects an installed Windows Terminal automatically, avoiding manual terminal, font, and launch changes by the user.

Windows startup first inspects the actual process token; if unprivileged, it requests UAC via `ShellExecuteW` with `runas`, and once approved prefers launching a new Windows Terminal window. When already running inside an elevated Windows Terminal, it uses the current window directly. Internal relaunch markers prevent repeated elevation or terminal relaunch loops, without substituting for an actual administrator token check. Cancellation or launch failure halts before config, certificate, and proxy initialization and shows a Unicode error dialog.

If `wt.exe` is not found, the existing console is kept without installing Windows Terminal or altering the system default terminal. Relaunches preserve the working directory, arguments, and explicit config path, avoid shell command concatenation, and escape Windows Terminal's semicolon command separator. Automated checks isolate UAC and Terminal window creation, verifying only startup orchestration and argument/path forwarding in real Windows child processes; end-to-end UAC and Terminal launch still require manual acceptance.
