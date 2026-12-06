# Ship Bundled FFmpeg in the Complete Bundle and Demote Managed Downloads to Fallback

[简体中文](0007-bundled-ffmpeg.md)

Status: Amended by [ADR 0010](0010-source-built-ffmpeg.en.md) (2026-10-25): starting in `v0.1.9`, **Bundled FFmpeg** switched to builds compiled from pinned official sources, while **Managed FFmpeg** fallback retained the third-party sources below. The **Managed FFmpeg** fallback location was further amended by [ADR 0015](0015-two-dir-layout-config-json-and-bounded-logs.en.md) (2026-12-02), moving to `<data>/tools/` instead of the **Download Directory**. Amends [ADR 0001](0001-managed-ffmpeg.en.md). The original decision context is preserved below.

## Context

The pinned Windows **Managed FFmpeg** download URL used in `v0.1.8` (a BtbN daily build from 2026-08-11) was pruned upstream and returned HTTP 404. The built-in SHA-256 also did not match older month-end builds, so changing only the tag would still fail checksum verification. The user requested bundling FFmpeg by default in new releases while fixing auto-download logic, and confirmed that the **Complete Bundle** should cover both Windows and macOS.

## Decision

- Ship **a single Complete Bundle** for each of Windows and macOS: `ffmpeg\ffmpeg.exe` on Windows, and `ffmpeg/ffmpeg-amd64` plus `ffmpeg/ffmpeg-arm64` outside `.app` on macOS, accompanied by `ffmpeg/LICENSE.txt` and root `THIRD-PARTY-NOTICES.md`. Drop FFmpeg-free slim packages.
- FFmpeg lookup priority: explicit `download.ffmpeg` > **Bundled FFmpeg** > **Managed FFmpeg**. Bundled binaries are verified for existence/executability and probed via `-version` with a timeout; results are cached per `(path, size, mtime)` and re-probed if replaced, avoiding repeated process spawns or large-file hashing during rendering. Missing or damaged binaries automatically fall back to **Managed FFmpeg**.
- Locate **Bundled FFmpeg** relative to `os.Executable()` rather than `Config.RootDir` (which points to the config directory when `WX_MINI_VIDEO_CONFIG` is set); on macOS, walk up from `.app/Contents/MacOS` to the parent directory of `.app`.
- Pin Windows **Bundled FFmpeg** to **gyan 9.0.2 essentials** (GPLv3, including full GPLv3 text and FFmpeg commit `946fcce07b`), and macOS **Bundled FFmpeg** to unmodified **Martin Riedl 9.0.2 amd64/arm64 builds** without `lipo` merging so original binaries remain verifiable and selected at runtime via `runtime.GOARCH`.
- Switch **Managed FFmpeg** to an ordered source list: Windows prefers gyan 9.0.2 with BtbN `2026-09-30` month-end 8.1 LGPL as fallback; macOS keeps both Martin 9.0.2 URLs. Each source pins its URL and SHA-256 independently so failures can fail over; stale markers invalidate and re-fetch automatically on digest changes without blocking startup.
- Packaging: `build.bat windows` produces the sole Windows **Complete Bundle** (downloading, SHA-256 verifying, and caching under `dist/`), and `build/macos` similarly fetches and verifies both Martin ZIPs. Verification scripts on both platforms update their expected archive inventories accordingly.

## Alternatives Considered

- **Embed via `go:embed`**: Keeps file count low, but bloats the Windows executable by ~100–165 MB, extracts a second copy on disk at first run, and increases GPL combined-work risk by embedding GPL binaries inside the main executable. Rejected.
- **Fix auto-download only without bundling**: Smallest diff, but still forces >100 MB first-run downloads and depends on long-term third-party URL availability, failing the out-of-the-box requirement. Rejected.
- **Self-build minimal LGPL FFmpeg**: Better size and licensing, but higher build and format-coverage effort; deferred for later evaluation.

## Consequences

- Archive sizes grow noticeably compared to `v0.1.8` (5 MB / 9.9 MB): ~42.6 MB on Windows and ~72.1 MB for the macOS universal **Complete Bundle**, enabling offline m3u8 merging.
- The project becomes an FFmpeg binary redistributor and must fulfill GPLv3/LGPLv3 corresponding-source obligations for network distribution (physical-media written offers do not apply). Starting in `v0.1.9`, self-built FFmpeg and corresponding source archives are published on the same Release, audited and checked by `build/verify-release-sources.py`. The main project remained MIT + Commons Clause at the time, clearly distinguished from bundled FFmpeg.
- Because macOS **Bundled FFmpeg** lives outside `.app`, dragging only `.app` out of the folder loses FFmpeg; docs instruct keeping the entire extracted folder. Signing and notarization cover only `.app`.
