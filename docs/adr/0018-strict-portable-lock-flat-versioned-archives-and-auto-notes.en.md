# Strict Portable Mode Lock, Versioned Flat ZIP Archives, and Automated Release Notes

[简体中文](0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.md)

Status: Implemented (2026-12-03); release notes clause amended (2026-12-06): root bilingual [CHANGELOG.en.md](../../CHANGELOG.en.md) (paired with `CHANGELOG.md`) is now the single source of truth, from which `release.yml` extracts bilingual (Chinese first, then English) Release Notes instead of using `--generate-notes`. Strict **Portable Mode** locking and versioned flat ZIP archive rules remain in effect. Amends **Data Directory** resolution in [ADR 0015](0015-two-dir-layout-config-json-and-bounded-logs.en.md) and packaging/release notes in [ADR 0017](0017-github-actions-release-pipeline.en.md).

## Context

Silently falling back to the user's home directory when a portable `data/` directory is unwritable creates split config, certificates, and download records elsewhere. Windows directory junctions also carry reparse-point attributes that must be rejected. Release ZIP filenames previously lacked version numbers, macOS archives added an extra wrapper directory, and hand-maintaining release bodies and per-version download links added release overhead.

## Decision

- Inspect `data` beside the executable with `os.Lstat`. When present, lock **Portable Mode** and require a writable regular directory—rejecting symlinks and Windows `FILE_ATTRIBUTE_REPARSE_POINT`, and aborting startup on failure. Resolve `~/.wx-mini-video` (**Installed Mode**) only when `data` does not exist; if `~/.wx-mini-video` exists, verify it is a writable regular directory, or if creating it, verify the user's home directory is a writable regular directory without symlinks or reparse points.
- Derive the version from `AppVer` in `main.go` (stripping leading `v`) and name archives `wx-mini-video-<version>-windows-x86_64.zip` and `wx-mini-video-<version>-macos-universal-unsigned.zip`. Place the executable/app, empty `data/`, `ffmpeg/`, `README.md`, and `THIRD-PARTY-NOTICES.md` directly at the ZIP root. Install scripts remove bundled `data/` to enter **Installed Mode**. The baseline manifest keeps `v0.3.0`'s historical asset names and inner paths so `fetch-ffmpeg` can verify and extract binaries accurately.
- Before releasing, validate consistency across the tag, `AppVer`, the GPLv3 corresponding-source manifest, and doc links, while blocking overwrites of published Releases. User docs link to the latest Release. The release pipeline preserves two ZIPs, three corresponding-source tarballs, unified `SHA256SUMS.txt`, and build provenance attestations, originally publishing with `gh release create --generate-notes --verify-tag` (later updated to extract from bilingual `CHANGELOG`), followed by post-publish corresponding-source verification.

## Consequences

- When a portable startup check fails, the error reports the exact path so the user can fix `data/`'s type or permissions; each mode stays strictly isolated to its selected **Data Directory**.
- Manual extraction should unpack into a dedicated folder so executables and bundled files stay together; package managers adopt the new versioned asset names and SHA-256 digests and remove empty `data/` during installation.
- Releases stay streamlined by keeping `AppVer`, bilingual `CHANGELOG`, and corresponding-source manifest links in sync.
