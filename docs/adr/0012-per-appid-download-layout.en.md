# Organize Downloads by Target AppID and Resource Category

[简体中文](0012-per-appid-download-layout.md)

Status: Implemented (2026-10-25). Amends the flat media download layout in [ADR 0002](0002-portable-runtime-data.en.md). The "keep runtime files in `downloads/` root" clause was later superseded by [ADR 0015](0015-two-dir-layout-config-json-and-bounded-logs.en.md) (2026-12-02), moving all non-media files into the **Data Directory** while preserving the two-level media hierarchy. Same-day requirement revisions added the live-stream directory and renamed `m3u8/` to the segmented-media directory (implemented below). File naming rules were later amended by [ADR 0014](0014-purple-flat-ui-and-readable-names.en.md).

## Context

Previously all downloaded media sat flat under `<download.dir>`: images, **Direct Video**, **Direct Audio**, merged m3u8 outputs, playlist caches, and runtime files mixed at one level. Old filenames began with `AppName_<8-char-candidate-ID>`; removing Mini Program names invalidated that prefix, and downloading from multiple Mini Programs left no directory-level indication of ownership (only `history.jsonl`, which previously lacked an AppID field).

The reference project archives one folder per item; because this tool discovers many candidates per session, one **Target Directory** per Mini Program with typed **Resource Category Directories** underneath fits better.

## Decision

- **Two-level hierarchy**: `downloads/<Target AppID>/<Resource Category Directory>/`, using six category folders (`图片` / images, `视频` / videos, `音频` / audio, `直播` / live streams, `分段媒体` / segmented media, `其他` / other). **Live Recording** is separated from regular videos; "All" is a summary view with no directory.
- **Ownership routing**: **Attributed Candidates** archive under their own AppID; **Unattributed Candidates** (`?`) archive under the active **Target AppID** at download time. `history.jsonl` records both `app_id` (target) and `source_app_id` (**Request Source AppID**) for auditing.
- **Co-locate Segmented Media artifacts**: Merged `.mp4` files, playlist caches (`<candidateID>.m3u8`), and temporary segment cache `.segments/` all live under `<Target Directory>/分段媒体/`, preserving segment cleanup semantics.
- **Archive by final verified type**: **HTTP-FLV Live Stream** recordings go into `直播/`, while finite FLV files go into `视频/`; candidates whose type is corrected during download must move to the right final directory. History, completion notices, and open-folder targets reflect the final path, with collision and unsaved-recording protection preserved across moves.
- **Keep runtime files at root (later moved in [ADR 0015](0015-two-dir-layout-config-json-and-bounded-logs.en.md))**: App/debug logs, `history.jsonl`, `ui.json`, exported root CA, **Managed FFmpeg**, and `.ffmpeg/` failure logs stay in the `downloads/` root and are never moved or deleted on target switch.
- **File naming**: `<type-prefix>_<YYYYMMDD-HHMMSS>_<8-char-candidate-ID>.<ext>` using local download start time, dropping Mini Program names and raw URL filenames.
- **No automatic migration of legacy data**: One-time deletion/overwrite of local legacy media, playlist caches, segments, and incomplete downloads was explicitly authorized by the user for this workspace; cross-layout resume or old-history repair is not required. Config, certificates, appearance, and FFmpeg remain intact, normal startup never clears downloads, and this local authorization must never be generalized into automatic cleanup for other users.
- **Safe AppID directory naming**: Sanitize invalid characters, reject `.`/`..`, guard Windows reserved device names, verify resolved paths remain within the download root, and reuse existing directories on case-sensitivity collisions.
- **Open folder (`o`/`Ctrl+O`)**: Open `<Target Directory>` when a target is selected and exists; otherwise open the **Download Directory** root.
- Extend `history.jsonl` with `app_id`, `kind`, `attribution`, and `source_app_id`, keeping append-only success-only semantics.

## Alternatives Considered

- **Flat category folders only (`downloads/图片/`...)**: Shallower paths, but mixes media across Mini Programs. Rejected.
- **Per-batch folders (`downloads/<AppID>-<timestamp>/`)**: Fragments repeated sessions of the same Mini Program and hurts browsing/deduplication. Rejected.
- **Separate `_unattributed/` bucket**: More literal attribution, but the user chose to file unattributed downloads under the active target while preserving source provenance in history.
- **Auto-migrate legacy downloads and caches**: Requires guessing attribution, live status, and legacy mappings; unnecessary since the user did not require keeping local old downloads.

## Consequences

- Downloader and sniffer path calculation unify across media outputs, m3u8 caches, `.segments/`, `history.jsonl`, and `o` open-folder actions; affected tests and docs update together.
- Deep paths under `.segments/` may approach Windows's 260-character limit and will need shorter segment directories and path-length guards.
- Downloading stale **Unattributed Candidates** after switching targets files them under the new target—an accepted trade-off mitigated by recording `source_app_id` in details and history.
- Docs clearly separate the new layout from one-time local cleanup so upgrades never imply automatic deletion of user files.

## Implementation Notes (2026-10-25)

- Implemented two-level layout `downloads/<Target AppID>/{图片,视频,音频,直播,分段媒体,其他}`, replacing old `m3u8/` with `分段媒体/`.
- Routed **HTTP-FLV Live Stream** recordings to `直播/`, finite videos (including confirmed finite FLV files) to `视频/`, **Segmented Media** merges/playlists/`.segments` to `分段媒体/`, and unknown files to `其他/`.
- Implemented `finalizeOutputPath` to relocate finished files by final confirmed type, adjust default prefix and `.flv` suffix, avoid existing files and unsaved recordings, and preserve original files with an explicit archival error (no success notice or history entry) if moving fails.
- Implemented AppID sanitization, `.`/`..` and traversal rejection, Windows reserved-name handling, `filepath.IsLocal` checks, and new `history.jsonl` fields.
- Kept legacy files untouched without auto-migration or startup cleanup.
- Deferred item: Windows 260-character deep-path protection for `.segments/<candidateID>/<contentID>/` was not added in this round and remains a follow-up item.
