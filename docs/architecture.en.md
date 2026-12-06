# Architecture and Maintenance Guide

[简体中文](architecture.md)

For user quick-start and troubleshooting, see [README.en.md](../README.en.md), [More usage tips](user-guide.en.md), and [macOS Preview](macos-usage.en.md). Maintenance references: [Glossary](../GLOSSARY.en.md), [ADRs](adr/), and [Changelog](../CHANGELOG.en.md).

## Architecture and layout

Single-binary Go TUI (Bubble Tea + native Go standard-library local proxy), Windows-first with an unsigned macOS preview.

| Path | Responsibility |
| --- | --- |
| `main.go`, `internal/system/` | Entrypoint, Windows Terminal reuse and double-click handoff, system proxy and process management |
| `internal/config/` | Portable mode locking vs installed mode resolution, strict `config.json` validation and atomic writes |
| `internal/logging/` | Bounded three-tier logging (`app.log` / `sniffer.jsonl` single `.prev` rotation, 20 retained `logs/ffmpeg/` files) |
| `internal/certificate/` | Root CA generation/reuse, thumbprint trust checks, ACL tightening with degraded warning, legacy shared cert cleanup |
| `internal/app/` | Orchestration of proxy, target, candidates, downloader, and logger; live stream status writeback |
| `internal/tui/` | Single main surface (target selector / target bar / tabs / flat action bar / table), appearance dropdown, mouse hit-testing |
| `internal/tui/ui/` | Appearance mode resolution (`config.json`), OS theme detection, purple flat palette, breakpoints, display width |
| `internal/tui/logo/` | Sixel/Kitty capability probing and encoding, 512×512 dual-theme personal tabby logo (graceful text fallback) |
| `internal/localproxy/`, `internal/localproxy/controller/` | Streaming HTTP/HTTPS forwarding, on-demand leaf certs, WebSocket passthrough, system proxy lifecycle |
| `internal/sniffer/` | Attribution filtering, business domain hints, media and HTTP-FLV live detection, title extraction, playlist cache |
| `internal/miniprogram/` | Targets, discovered list (with domain hints), candidate store, six tabs, per-type resource directories |
| `internal/minidownload/` | Direct, segmented, and HTTP-FLV live downloads; readable title naming; final-type archiving |
| `scripts/windows/` | `build.bat`, Windows FFmpeg fetching, package verification, `.syso` icon generation (`genicon/`) |
| `scripts/macos/` | Universal macOS packaging, `Info.plist`, entitlements, `sign-macos.sh`, `verify-macos.py` |
| `scripts/ffmpeg/` | Pinned source-built LGPLv3 FFmpeg scripts, fixture verification, `release-ffmpeg-baseline.json`, `verify-release-sources.py` |
| `scripts/release/`, `.github/workflows/release.yml` | Tag-driven release pipeline: guard checks, baseline FFmpeg & corresponding source staging, `SHA256SUMS.txt`, provenance attestations, and bilingual `CHANGELOG` note extraction |

Core boundaries follow recorded ADRs:

- **Program/data separation**: `data/` beside the binary locks Portable Mode and requires a writable regular directory (rejecting symlinks and Windows reparse points). Only when `data/` is absent does the app resolve `~/.wx-mini-video` ([ADR 0015](adr/0015-two-dir-layout-config-json-and-bounded-logs.en.md), [ADR 0018](adr/0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.en.md)).
- **Startup and privileges**: Windows CLI launches reuse the active terminal; only double-clicking `.exe` into standalone `conhost.exe` hands off to Windows Terminal ([ADR 0016](adr/0016-windows-terminal-reuse.en.md)). The app runs unprivileged and writes `HKCU` proxy settings, invoking UAC only for certificate store actions ([ADR 0009](adr/0009-user-scoped-windows-runtime.en.md)). macOS manages active network service proxies via system authorization and trusts the cert in the user keychain ([ADR 0006](adr/0006-macos-portable-distribution.en.md)).
- **Native local proxy**: Media streams forward with zero body buffering; targeted responses are passively observed up to 4 MiB. See [ADR 0020](adr/0020-native-local-proxy-and-clean-room-mit.en.md) for leaf cert signing, idempotent shutdown, and MIT relicensing.
- **Discovery and strict attribution**: Proxy and discovery start automatically (`target.app_id` only prefills the input). Only requests with a `servicewechat.com/<AppID>/<ver>/page-frame.html` Referer matching the target are attributed; other media appear marked `?` ([ADR 0008](adr/0008-target-attribution.en.md)).
- **UI, tabs, and naming**: Six fixed tabs (`All / Images / Videos / Audio / Live / Segmented`), continuous HTTP-FLV recording stopped via `x` or stream end (no HLS live recording, [ADR 0013](adr/0013-live-stream-recording.en.md)), downloads organized by `<download.dir>/<Target AppID>/<category>` with readable titles ([ADR 0011](adr/0011-single-main-surface-ui.en.md), [ADR 0012](adr/0012-per-appid-download-layout.en.md), [ADR 0014](adr/0014-purple-flat-ui-and-readable-names.en.md)).

## Configuration, logs, and certificates

All global settings and appearance preferences live in `<data>/config.json` (`version: 1`). Unknown or duplicate keys and out-of-range values are rejected; edits take effect on restart (UI appearance switches write back atomically).

| Key | Default | Meaning |
| --- | --- | --- |
| `version` | `1` | Schema version, fixed at `1` |
| `appearance` | `"system"` | Appearance mode: `system` / `light` / `dark` |
| `download.dir` | `""` | Defaults to `<data>/downloads`; supports `~/` expansion |
| `download.ffmpeg` | `""` | Explicit FFmpeg path (highest priority; legacy `"ffmpeg"` treated as empty, no PATH lookup) |
| `download.mode` | `"auto"` | Concurrent prefetch for ≥20 segments, else local proxy to FFmpeg; options: `prefetch` / `remote-ffmpeg` |
| `download.segment_concurrency` / `segment_retries` | `6` / `3` | Prefetch concurrency (`1–64`) and retries (`0–20`) |
| `download.keep_segments` | `false` | Retain segment cache after successful merge |
| `capture.show_unattributed` | `true` | Collect and show unattributed media |
| `proxy.system` | `true` | Set Windows/macOS system proxy on start and restore on exit |
| `proxy.hostname` / `proxy.port` | `"127.0.0.1"` / `2023` | Local listen host and port (`1–65535`) |
| `proxy.skip_install_root_cert` | `false` | Skip root CA trust installation and legacy cert check (local cert generation still runs) |
| `proxy.upstream_proxy` | `""` | Upstream proxy URL |
| `target.app_id` | `""` | Initial prefill for target input; does not auto-confirm |
| `cert.file` / `cert.key` | `""` / `""` | Paired PEM certificate and private key overriding auto-generated CA |

- **FFmpeg priority**: `download.ffmpeg` > bundled FFmpeg (`<program>\ffmpeg\ffmpeg.exe` or `<program>/ffmpeg/ffmpeg-amd64|arm64`) > managed download under `<data>/tools/` ([ADR 0007](adr/0007-bundled-ffmpeg.en.md), [ADR 0010](adr/0010-source-built-ffmpeg.en.md), [ADR 0015](adr/0015-two-dir-layout-config-json-and-bounded-logs.en.md)).
- **Private root CA**: Stored at `<data>/certificates/root-ca.pem` (public cert exported to `<data>/WxMiniVideoRoot.cer`), checking for legacy shared fingerprint `D70CD039051F77C30673B8209FC15EFA650ED52C` ([ADR 0005](adr/0005-local-ca-lifecycle.en.md)). Permissions tighten to current-user ACL / `0600` when supported; **never share portable folders containing `data/certificates/`**.
- **Bounded logs & history**: `logs/app.log` (rotates to `.prev` at 1 MiB; while the TUI runs, Go standard logs are captured and written here only as sanitized summaries—a dedicated summary for idle HTTP connection anomalies and `Go diagnostic` as the fallback for other Go standard logs), `logs/sniffer.jsonl` (only with `--debug` or `WX_MINI_VIDEO_DEBUG=1`, rotates at 2 MiB), `logs/ffmpeg/<candidate>.log` (keeps last 20), and append-only `<data>/history.jsonl`.

## Troubleshooting

User-facing configuration and troubleshooting tables live in [More usage tips](user-guide.en.md).

## Development and distribution

Build, test, and release commands are documented in [Development and Releases](development.en.md).
