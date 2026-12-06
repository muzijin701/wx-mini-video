# Changelog

[简体中文](CHANGELOG.md)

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
