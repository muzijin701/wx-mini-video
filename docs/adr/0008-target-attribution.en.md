# Target Attribution: Strict Referer Matching Plus Type-Classified Unattributed Media

[简体中文](0008-target-attribution.md)

Status: Confirmed (2026-10-25). Amends [ADR 0003](0003-target-appid-filtering.en.md).

Subsequent category revision: attribution semantics remain unchanged; `v0.2.0` split live streams into their own category and renamed the m3u8 category to **Segmented Media** (see [ADR 0011](0011-single-main-surface-ui.en.md) and [ADR 0013](0013-live-stream-recording.en.md)). The original category labels from the time of this decision are kept below.

## Context

Since `v0.1.4`, target attribution accepted only Referers matching `https://servicewechat.com/<AppID>/<version>/page-frame.html` exactly. In real traffic, videos are often requested by H5/web-view shells (calling `wx.miniProgram`) or native players/CKPlayer with an H5 Referer or no Referer at all; one tested course site even returned HTTP 403 for page-frame Referers. Strict gating therefore dropped videos before classification, looking like "videos cannot be detected" (the `v0.1.7` release screenshot showed 168 JSON images and 0 videos).

## Decision

- **Keep strict attribution for Attributed Candidates**: Only requests whose Referer parses to a page-frame URL matching the **Target AppID** count as **Attributed Candidates** (marked confirmed).
- **Include Unattributed Candidates by media type**: Media responses (images, **Direct Video**, **Direct Audio**, m3u8) with unknown sources or other AppIDs are merged into their matching tabs as **Unattributed Candidates** (marked `?`). Shown by default and toggleable in config; downloads replay the actual media request headers (including Referer/Cookie) to pass hotlink checks.
- **Unknown-binary fallback**: Requests with a matched AppID, status 200/206, unknown `Content-Type` (such as `application/octet-stream`), and size ≥256 KB enter the target list as unknown-file candidates without automatic caching or downloading.
- **Enhanced JSON detection**: Support adjacent-field concatenation (e.g., `url` + `urlToken`) and extensionless URLs under strongly media-related field names.
- **H5 page/script scanning**: Scan proxied local HTML/JS responses (≤4 MiB containing `miniProgram`, `jweixin`, `ckplayer`, or `<video` markers) for inline video, m3u8, and audio URLs, adding them by type as **Unattributed Candidates**. Candidates use the page URL as Referer, reuse page Cookie/Authorization only for same-origin media (retaining only public metadata cross-origin), and are superseded once a real media request supplies actual auth headers (subsequent page scans do not overwrite them). Opening an H5 detail page surfaces candidates immediately without waiting for playback; scanned items are labeled as H5 page/script scans (unverified by playback) and never marked as **Attributed Candidates**.
- **Separate generation tracking**: **Attributed Candidates** check in-flight responses against the target generation, whereas **Unattributed Candidates** track an independent clear generation—surviving target confirmation/switching while still invalidating stale pre-clear responses.
- **Capture during discovery**: Before a target is confirmed, no **Attributed Candidates** are recorded and no playlists are cached, but **Unattributed Candidates** (including H5 page scans) are already collected so media loaded on the Mini Program's first screen is not lost before confirmation.
- **Optional Phase 2**: Only evaluate origin-based attribution for web-view documents after diagnostic logs confirm document request Referers; do not implement or claim indiscriminate capture beforehand.

## Alternatives Considered

- **Relax `requestAppID` parsing** (accept query/port/origin variants): Still misses H5 and empty-Referer requests, and servers may reject page-frame Referers. Rejected.
- **Revert to `v0.1.3` unfiltered capture**: Captures videos, but mixes traffic from other Mini Programs, Channels, and Official Accounts, undermining a clean list. Rejected.
- **Capture everything with manual user claiming (like `res-downloader`)**: High UI noise and no attribution; adopted only its unknown-binary fallback and inline type-merging ideas.

## Consequences

- Users can find and download H5/web-view videos directly under their media type tabs; **Attributed Candidates** and **Unattributed Candidates** appear together, distinguished by `✓`/`?` markers without switching lists.
- **Unattributed Candidates** may include media from outside the active Mini Program, requiring capacity limits and documentation noting unreliable attribution.
- H5 page scanning surfaces candidates on page load and may list more items than actually played; download failures expose expired or auth-gated URLs for the user to judge.
- Strict attribution remains the default path, with clear confirmed/unconfirmed indicators for trustworthiness.
