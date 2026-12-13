# Changelog

[简体中文](CHANGELOG.md)

## v2.0.0 (2026-12-13)

### Breaking Changes

- **Removed Portable Mode; unified default Data Directory at `~/.wx-mini-video/`**: Unpacked archives, install scripts, Scoop, Homebrew, and source runs all default to `~/.wx-mini-video/` for the current OS user, overridable per launch only with `--data-dir <path>`. Release ZIPs no longer ship `data/`, and creating `data/` beside the binary has no effect.
  - **Manual migration from legacy portable `data/`**: Users already using `~/.wx-mini-video/` do not need to move any files. If your previous data lives in `data/` next to an older binary, quit the old version completely and back up your files (back up both directories separately if both contain data), copy what you want to keep (`config.json`, `certificates/`, `downloads/`, `history.jsonl`) into `~/.wx-mini-video/`, and verify the new version works before removing the old folder. The new version never scans, moves, or deletes old `data/` folders automatically.
- **Relative `download.dir` now anchors to the active Data Directory**: Relative values in `config.json` (such as `"videos"`) now resolve under `<Data Directory>/videos` instead of the launch working directory. **Upgrade note**: If you previously used a relative `download.dir` and want to keep saving to the original folder, change it to an absolute path before upgrading; existing files stay where they are.
- **`config.json` schema upgraded to `version: 2` (automatic in-place upgrade)**: Moved top-level `appearance` into `ui.appearance` and incremented the independent schema integer to `2`. On normal startup, valid `version: 1` files are strictly validated, converted in memory, and atomically replaced in place with no backup file. Unknown higher versions abort startup leaving the file untouched.

### Added & Improved

- **Standard read-only CLI flags**: Added `--help`/`-h`, `--version`/`-v` (outputs `wx-mini-video 2.0.0`), `--paths`, and `--data-dir <path>`, rejecting unknown flags. Read-only queries run before terminal handoff and the instance lock, creating no files/directories and never upgrading config or changing permissions. When `config.json` is malformed or unreadable, `--paths` still prints known paths and states why the download directory cannot be determined.
- **Per-user single-instance lock**: Enforces one active `wx-mini-video` instance per OS user via a Windows named mutex (`Local\wx-mini-video-instance`) or a user-scoped `flock` under `$TMPDIR` on macOS. Launching a second instance—even with a different `--data-dir`—exits cleanly before modifying the system proxy and never creates `~/.wx-mini-video/`.
- **Security and reliability hardening**:
  - Unified runtime log rotation for both `logs/app.log` and `logs/sniffer.jsonl` at 1 MiB with a single atomic `.prev` backup (`logs/ffmpeg/` still keeps the latest 20 logs), adding Windows reparse-point checks and brief sharing-violation retries to both config replacement and log rotation.
  - Tightened app-owned sensitive directories/files to `0700`/`0600` on macOS/Linux at creation and startup (never following symlinks or recursing into download directories); on Windows, emits a reminder when `--data-dir` is outside the user home directory while keeping dedicated ACL tightening on `certificates/` and `root-ca.pem`.
  - Startup still succeeds when `download.dir` points to a temporarily disconnected or unwritable drive; only download and open-folder actions are blocked (keeping the configured path so retrying works without restart once the drive returns).
  - Normalized relative `--data-dir` arguments to absolute paths before Windows Terminal / macOS Terminal handoff so the caller's working directory is preserved.

## v1.0.1 (2026-12-06)

- Fixed Go HTTP diagnostic logs overwriting the full-screen TUI; while the TUI is running, only sanitized anomaly summaries are written to the rotating `logs/app.log`.

## v1.0.0 (2026-12-06)

### Architecture & Licensing

- **Native local proxy and clean-room MIT rebuild**: Removed vendored `third_party/echo/` and `github.com/ltaoo/echo`, replacing them with a Go standard-library local proxy (`internal/localproxy/`) and standalone media sniffer (`internal/sniffer/`). Normalized the Go module path to `github.com/muzijin701/wx-mini-video`. Starting with `v1.0.0`, project-authored code uses the MIT License (`v0.3.1` and earlier releases remain under MIT with the Commons Clause condition).

### Engineering, Docs & Releases

- Added a unified Windows + macOS `ci.yml` workflow, added `concurrency` guards across all GitHub Actions workflows, and pinned all remaining Actions to full commit SHAs.
- Adopted root bilingual `CHANGELOG.md` / `CHANGELOG.en.md` as the single source of truth for release notes, extracted automatically by `release.yml`.
- Hardened `install.sh` and `install.ps1` to reject symlink/reparse-point install targets and report rollback failures explicitly.
- Standardized user/architecture docs (`docs/user-guide.md`, `docs/architecture.md`), relative README links, exact uninstall commands, and bilingual repository documentation.

## v0.3.1 (2026-12-03)

### Fixes & Improvements

- Tightened portable `data/` path and config validation, and handled canonical SID aliases in Windows ACL checks.
- Aligned the `v0.3.1` release pipeline and cross-platform install/upgrade docs while keeping macOS preview instructions.

## v0.3.0 (2026-12-02)

### Breaking Changes

- **Separated program/data directories and `config.json`**: Installed copies now store data under `~/.wx-mini-video/`, while portable copies lock to `data/` next to the binary. Legacy YAML configs, appearance caches, old download layouts, and legacy shared root certificates are not migrated automatically. **Upgrade steps**: Back up your previous settings and downloads before upgrading from `v0.2.1` or earlier, trust the new root certificate when prompted, and reapply settings in the new `config.json`.

### Added & Improved

- Introduced the purple flat single-surface TUI, readable resource title naming, bounded three-tier logging, and flat versioned release ZIPs.
- Added Scoop, Homebrew, and one-line script distribution alongside the GitHub Actions release pipeline and build provenance attestations.

## v0.2.1 (2026-11-26)

- Completed bundled source-built LGPLv3 FFmpeg distribution and GPLv3 corresponding source verification.
- Improved Windows Terminal reuse and media download reliability.

## v0.2.0 (2026-10-25)

- Redesigned the TUI into a single branded main surface with a unified target selector and removed redundant Mini Program name prompts.
- Added HTTP-FLV live stream detection/recording and per-AppID, per-media-type download directory layout.

## v0.1.3 (2026-08-11)

- Improved managed FFmpeg recovery instructions and local root CA lifecycle management.

## v0.1.1 (2026-08-11)

- Extracted resource titles near JSON media fields to make download targets easier to identify.
- Added the `i` shortcut to inspect resource details (URL, source, header summary, and cache path).
- Added `.part` resume support for direct downloads and recorded completed downloads in `downloads/history.jsonl`.

## v0.1.0 (2026-06-28)

- Initial standalone release for sniffing and downloading desktop WeChat Mini Program media.
