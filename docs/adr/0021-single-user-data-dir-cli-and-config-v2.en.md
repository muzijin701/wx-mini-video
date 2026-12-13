# ADR 0021: Single User Data Directory, Read-Only CLI, `config.json` v2, and Per-User Single-Instance Lock

[简体中文](0021-single-user-data-dir-cli-and-config-v2.md)

Status: Accepted (2026-12-13). Revises portable mode, config schema, and log rotation limits from [ADR 0015](0015-two-dir-layout-config-json-and-bounded-logs.en.md) and [ADR 0018](0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.en.md).

## Context

Previously, unpacked release archives shipped an empty `data/` directory to lock Portable Mode, while package managers and install scripts deleted `data/` to select `~/.wx-mini-video/`. Switching from an unpacked archive to Scoop, Homebrew, or an install script switched to a separate config store, and downstream distribution sources had to carry `data/` cleanup steps. Relative `download.dir` paths also depended on the launch working directory, and the binary lacked read-only CLI queries and a per-user single-instance lock.

## Decision

- **Abolish Portable Mode in favor of a single user Data Directory**: Unpacked archives, install scripts, Scoop/Homebrew installs, and source runs all default to `~/.wx-mini-video/`. Release ZIPs no longer ship `data/`, and manually creating `data/` beside the binary has no effect.
- **`--data-dir` and read-only CLI queries**: Support `--help`/`-h`, `--version`/`-v` (printing `wx-mini-video <X.Y.Z>`), `--paths`, and `--data-dir <path>` (no parallel environment variable). Relative `--data-dir` resolves from the invoking working directory and is normalized to an absolute path before Windows/macOS terminal handoff. Read-only queries run before terminal handoff and before acquiring the instance lock, creating no directories, configs, logs, or probe files and never upgrading config or changing permissions. Symlinks and Windows reparse points are rejected, failing closed without falling back to `~/.wx-mini-video/`.
- **`config.json` v2 and atomic in-place upgrade**: Bump the independent integer schema version to `version: 2`, moving top-level `appearance` into `ui.appearance`. On normal startup, valid `version: 1` configs are strictly validated, converted in memory to `version: 2`, re-validated, and atomically replaced in place (no backup file); `version: 2` is read without rewriting; higher unknown versions abort startup leaving the file intact. Relative `download.dir` paths now anchor to the active Data Directory. Temporarily unavailable download drives still allow startup, blocking only download/open operations without redirecting to the system drive and allowing immediate retry once available.
- **Permissions, unified 1 MiB logs, and per-user single-instance lock**: macOS/Linux use `0700` for the Data Directory and sensitive subdirectories and `0600` for configs and logs, tightening existing sensitive files on normal startup without following symlinks or recursing into download directories. Windows relies on user-home isolation, warns when `--data-dir` is outside the user home directory, and keeps dedicated ACL tightening on `certificates/` and `root-ca.pem`. Both `app.log` and `sniffer.jsonl` rotate atomically at 1 MiB to a single `.prev` (with reparse-point checks and brief Windows sharing-violation retries); `logs/ffmpeg/` keeps the latest 20 logs. A per-user OS lock (`Local\wx-mini-video-instance` mutex on Windows, user-scoped `flock` under `$TMPDIR` on macOS) prevents concurrent instances even with different `--data-dir` values without creating `~/.wx-mini-video/`.
- **Manual migration of legacy `data/`**: The app never scans, moves, or deletes legacy `data/` beside old binaries; users back up and copy files manually to `~/.wx-mini-video/`.

## Consequences

- Moving the program directory or switching install channels preserves config, root CA, and download history, while release ZIPs, install scripts, and package sources no longer carry `data/` removal logic.
- Existing users with legacy portable `data/` or relative `download.dir` values need a one-time manual migration or path update when upgrading to `v2.0.0`.
