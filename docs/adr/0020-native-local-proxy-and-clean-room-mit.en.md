# ADR 0020: Native Local Proxy and MIT Relicensing After Clean-Room Rebuild

[简体中文](0020-native-local-proxy-and-clean-room-mit.md)

Status: Adopted (2026-12-06)

## Context

The **Local Proxy** previously depended on Echo and local patches. A clean-room rebuild decouples proxy lifecycle from **Media Sniffing**, trims transitive dependencies, and establishes a clear licensing boundary between new and historical releases.

## Decision

- Remove `third_party/echo/`, `github.com/ltaoo/echo`, more than twenty unused transitive dependencies, and `internal/interceptor/`. A pure Go standard-library [Local Proxy](../../internal/localproxy/) handles forwarding and passive observation, its [controller](../../internal/localproxy/controller/) manages startup/shutdown and system proxy configuration, and [Media Sniffing](../../internal/sniffer/) consumes observed traffic.
- Pin three runtime boundaries for the **Local Proxy**:
  1. Zero body buffering with direct streaming forwarding for media and **HTTP-FLV Live Streams**. The sniffer selectively captures text, JSON, HTML, and m3u8 response bodies passively during forwarding, capped at 4 MiB per response.
  2. On-demand in-memory leaf certificate issuance preferring TLS SNI and falling back to the `CONNECT` hostname when SNI is absent. Idempotent `Close()` shuts down listeners and connections and clears the leaf certificate cache.
  3. Transparent forwarding of WebSocket `Upgrade` handshakes with bidirectional passthrough once upgraded.
- Clean-room rewrite the remaining upstream-derived files (`internal/certificate/`: 3 files; `internal/system/`: 7 files) and audit `main.go` and `internal/config/config.go`.
- Normalize the Go module path to lowercase `github.com/muzijin701/wx-mini-video` and remove legacy `exclude` and `replace` blocks carried over for Go 1.20 compatibility.
- Keep the existing GitHub repository and full commit history without force-pushing. Project code adopts the [MIT License](../../LICENSE) starting with `v1.0.0`, while `v0.3.1` and earlier historical releases remain under the original MIT + Commons Clause license.

## Alternatives Considered

- Continuing to maintain local Echo patches would carry forward upstream proxy behavior and transitive dependency maintenance costs.
- Creating a fresh repository or rewriting history would fracture existing commits, issues, and release records.

## Consequences

- The project directly owns leaf certificate signing, streaming forwarding, connection cleanup, and WebSocket upgrade passthrough while keeping attribution rules from [ADR 0008](0008-target-attribution.en.md).
- Cutting `v1.0.0` updates `AppVer` and the FFmpeg corresponding-source manifest together. Bundled third-party components remain under their respective licenses; see [Third-Party Notices](../../THIRD-PARTY-NOTICES.en.md).
