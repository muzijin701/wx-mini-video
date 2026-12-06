# Two-Directory Separation, Single config.json, and Three-Tier Bounded Logs

[简体中文](0015-two-dir-layout-config-json-and-bounded-logs.md)

Status: Implemented (2026-12-02). Supersedes [ADR 0002](0002-portable-runtime-data.en.md); amends root CA private-key storage in [ADR 0005](0005-local-ca-lifecycle.en.md), **Installed Mode** layout in [ADR 0006](0006-macos-portable-distribution.en.md), **Managed FFmpeg** location in [ADR 0007](0007-bundled-ffmpeg.en.md), and root runtime files in [ADR 0012](0012-per-appid-download-layout.en.md).

**Data Directory** resolution is governed by the strict **Portable Mode** lock rules in [ADR 0018](0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.en.md).

## Context

The previous layout scattered files across three places:

- `wx-mini-video.yaml` sat beside the executable;
- App logs, debug logs, `ui.json`, `history.jsonl`, exported public cert, `.ffmpeg/` failure logs, and **Managed FFmpeg** all mixed at the **Download Directory** root;
- Local root CA private keys lived separately in OS support/cache directories (`%LOCALAPPDATA%\wx-mini-video\certificates` on Windows; `~/Library/Application Support/wx-mini-video/certificates` on macOS).

This prevented Scoop, Homebrew, and one-line install scripts from cleanly separating program binaries from user data. Specifically, Windows `install.ps1` installed into `%LOCALAPPDATA%\wx-mini-video`, colliding with the CA certificate path so directory-replacement upgrades accidentally deleted the root CA private key. Meanwhile, configuration depended on heavy `spf13/viper`, lacked schema versioning or unknown-key validation, split settings from `ui.json`, and app/`--debug` logs grew unbounded while reopening files on every write.

## Decision

- **Keep the Go single-binary TUI core**: Retain Go, Bubble Tea TUI, and local MITM proxy rather than rewriting in `uv + Python`; adopt only the two-directory layout, single `config.json`, and three-tier bounded logging patterns from `seu-lecture-reserve-http`.
- **Two-directory model & two-level Data Directory resolution**:
  - Expose only **Program Directory** and **Data Directory**. **Program Directory** holds read-only executables, **Bundled FFmpeg** (`ffmpeg/`), `THIRD-PARTY-NOTICES.md`, and `README.md`.
  - Resolve **Data Directory** in two steps, aborting with an error if neither is writable (never falling back to OS temp/cache dirs):
    1. **Portable Mode**: a writable `data/` subdirectory exists beside the **Program Directory**;
    2. **Installed Mode**: `~/.wx-mini-video` under the current user's home directory (creatable or already writable).
  - Pre-create an empty `data/` directory at the root of GitHub Releases **Complete Bundles** (no pre-baked config file) so extraction defaults to **Portable Mode**. One-line install scripts (Windows `%LOCALAPPDATA%\Programs\wx-mini-video`, macOS `~/.local/share/wx-mini-video`), Scoop, and Homebrew remove `data/` on install to enter **Installed Mode**, allowing safe **Program Directory** replacement on upgrade without touching user data (install scripts also adopt `SHA256SUMS.txt` checks, marker allowlists, and failure rollback).
- **Data Directory internals & narrowed Download Directory**:
  - `<Data Directory>/config.json`: sole configuration file.
  - `<Data Directory>/certificates/root-ca.pem`: tool-generated root CA certificate and private key (unified inside the active **Data Directory** for both modes, removing the earlier user-dir exception); public cert exported to `<Data Directory>/WxMiniVideoRoot.cer`.
  - **Private-key permission degradation boundary**: On ACL-capable filesystems, continue rejecting symlinks/non-regular files and enforce Windows NTFS ACL or macOS `0600`. If a **Portable Mode** directory resides on FAT32/exFAT where ACL tightening fails, **degrade gracefully with an explicit warning** and warn in user docs never to share portable folders containing `data/certificates/`.
  - `<Data Directory>/logs/`: three-tier log directory.
  - `<Data Directory>/history.jsonl`: append-only successful download history (never rotated or truncated).
  - `<Data Directory>/tools/`: **Managed FFmpeg** (`ffmpeg.exe`/`ffmpeg` and verification marker), no longer written into the **Download Directory**.
  - **Download Directory**: narrowed to **finished media and segment temp files only** (preserving `<Target AppID>/<Resource Category Directory>` from [ADR 0012](0012-per-appid-download-layout.en.md)), defaulting to `<Data Directory>/downloads/` and overridable via `download.dir` in `config.json`.
- **Single `config.json` contract**:
  - Remove `spf13/viper`, `wx-mini-video.yaml`, `downloads/ui.json`, and `WX_MINI_VIDEO_CONFIG`, using Go standard-library `encoding/json`.
  - Require `version: 1` with `snake_case` keys (e.g., `download.segment_concurrency`, `proxy.skip_install_root_cert`, `target.app_id`), strict range validation, and rejection of unknown or duplicate keys.
  - Fold **Appearance Mode** (`appearance`: `"system"` / `"light"` / `"dark"`) into `config.json`, persisting TUI switches atomically via temp file + `Sync` + `Rename`.
  - Auto-generate a default `<Data Directory>/config.json` on first run if absent.
- **Three-tier bounded logging**:
  - `logs/app.log`: operational summary log (backing the TUI log panel via `log/slog` with a persistent file handle).
  - `logs/sniffer.jsonl`: structured JSONL sniffing diagnostics enabled only with `--debug` (retaining URL query, Referer, and Cookie redaction).
  - `logs/ffmpeg/`: failed FFmpeg merge logs retaining at most the 20 most recent files by mtime.
  - **Zero-dependency single `.prev` rotation**: atomically rotate `app.log` (>1 MiB) and `sniffer.jsonl` (>2 MiB) to `.prev` on startup and across runtime write thresholds, rejecting symlinks.
- **Clean break without legacy auto-migration**:
  - Explicitly **do not auto-migrate** legacy `wx-mini-video.yaml`, `downloads/ui.json`, old `%LOCALAPPDATA%\wx-mini-video\certificates` / `~/Library/Application Support/wx-mini-video/certificates` key paths, or old `downloads/` root runtime files; document upgrade notes clearly in release notes and docs.

## Alternatives Considered

- **Rewrite in `uv + Python`**: Would rewrite ~12k LOC of Go business logic, ~8k LOC of tests, and proxy adapters while losing Go's streaming MITM throughput, instant TUI startup, single-binary cross-compilation, and minimal macOS notarization surface. Rejected.
- **Use OS/XDG multi-directory layouts or default Installed Mode downloads to `~/Downloads/wx-mini-video`**: Scatters config, logs, state, and downloads, breaking structural parity between modes; `Ctrl+O` and `download.dir` already give convenient access.
- **Keep CA private key in OS user dir and abort on ACL failure in Portable Mode**: More conservative, but breaks self-contained **Portable Mode** expectations and blocks USB drive usage; unifying into **Data Directory** with degraded warnings and clear docs balances usability and safety.
- **Use `config.toml` or keep YAML + separate `ui.json`**: `config.json` needs zero external dependencies, avoids comment-loss surprises, and unifies **Appearance Mode** cleanly.
- **Auto-migrate legacy config and CA keys**: Adds one-off probing and migration branches with long-term test/maintenance cost; clean cutover preferred.
- **Add a third-party log rotation library (e.g., `lumberjack`)**: Startup + threshold single-`.prev` rotation bounds disk usage with zero extra dependencies.

## Consequences

- Eliminates the `install.ps1` upgrade bug that wiped local CA private keys; **Portable Mode** and **Installed Mode** share identical **Data Directory** layouts, and **Download Directory** contains only user media.
- Removes `spf13/viper` and dozens of transitive dependencies from `go.mod`; all settings and **Appearance Mode** persist in one place.
- Existing users upgrading must reapply custom settings in `config.json` and re-trust the newly generated root CA once.
- Implementation updates config loading, certificate paths/ACL fallback, bounded logging, downloader/FFmpeg paths, macOS App Translocation checks (checking bundle assets/`data/` instead of `wx-mini-video.yaml`), packaging/verification/install scripts, Scoop/Homebrew manifests, and documentation.
