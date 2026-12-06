# HTTP-FLV Live Stream Detection and Continuous Recording

[简体中文](0013-live-stream-recording.md)

Status: Implemented (2026-10-25). Motivated by user feedback that Mini Program **HTTP-FLV Live Streams** were downloaded as regular videos. Same-day requirement revisions gave live streams a dedicated tab and directory and renamed m3u8 to **Segmented Media**; implementation notes are recorded at the end.

## Context

Mini Program live streams commonly use HTTP-FLV: URLs like `.../<id>_esd.flv` returning `video/x-flv` over a long-lived chunked connection with no `Content-Length`, duration, or natural EOF. Previous behavior failed in three ways:

- `.flv` was absent from `ClassifyByURL` and lacked a `Content-Type` branch; JSON candidates fell back to low-confidence field-name heuristics (`kind=video`, `suffix=.mp4`), producing `xxx.flv.mp4` files that players failed to parse as MP4.
- Direct download ran `io.Copy` to EOF and verified declared response length; live streams never ended and had no length, showing unknown progress until force-quit and leaving an unplayable `.part` file.
- Live FLV streams never appeared under m3u8 because HTTP-FLV and HLS are separate protocols and the player never requested a playlist.

## Decision

- **Classification & tabs**: Recognize `.flv` URLs and `video/x-flv`, `video/flv`, and `application/x-flv` with `.flv` suffix. Live candidates appear only in the **Live** and **All** tabs, never mixed into regular **Videos**. Mark **Suspected Live Streams** explicitly and reclassify them back to **Videos** once confirmed as finite files; no separate transport kind is needed for tab filtering.
- **Category directories**: Save confirmed **Live Recordings** to `直播/` and finite FLV files to `视频/`; late-confirmed streams relocate and update `history.jsonl` per amended [ADR 0012](0012-per-appid-download-layout.en.md).
- **Detection**: Add `Live bool` to candidates. Mark live when response has an FLV `Content-Type` and unknown length (chunked). Flag `.flv` URLs discovered via JSON/H5 (prior to response headers) as **Suspected Live Stream**, letting real response headers take precedence (clearing the flag if `Content-Length` is present). During download, verify both headers and the leading `FLV` magic bytes so regular chunked downloads are not misclassified as live.
- **Recording semantics**: Never send `Range` headers or resume **Suspected Live Streams**. Confirmed live downloads enter state `recording` with `Total=-1` and skip length verification; server close/EOF commits recorded bytes as the final `.flv`. Pressing `x` or confirming quit cancels the download context, commits `.part` to `.flv`, returns `ErrRecordingStopped`, and writes `history.jsonl`. Unexpected mid-stream drops (network loss, `unexpected EOF` while `ctx` is not cancelled) also commit captured data and log history, returning `ErrRecordingInterrupted` with the cause. Commit failures keep `.part` intact and surface the real error—only true context cancellation maps to stopped, never masking save failures. Stopping a normal download preserves `.part` and returns `ErrDownloadStopped`.
- **Retries**: Default-named retries look up leftover `.part` files by candidate ID and inspect file contents before reusing: files starting with `FLV` magic bytes are unsaved live recordings and are never reused; new recordings allocate a fresh name in a single collision loop avoiding both finished files and same-candidate `.part` variants (`_2`, etc.). Normal downloads continue resuming from leftover `.part` basenames. Live streams and custom output names never overwrite prior recordings. Candidates confirmed live only at download time fix their final suffix to `.flv`.
- **No automatic recording cap**: Do not auto-stop by duration or size in this round; stopping is purely user-driven, leaving configurable caps for future work.
- **Graceful quit flow**: Confirming quit during an active download or **Live Recording** cancels the download first and waits for `downloadMsg` finalization (committing live recordings or preserving normal `.part`) before restoring the proxy and exiting. Auto-exit proceeds only on clean completion, `ErrRecordingStopped`, `ErrDownloadStopped`, or saved `ErrRecordingInterrupted`; real save errors abort auto-exit so the user sees the error and retains `.part`.
- **UI presentation**: Display "Live Stream" in the type column, logs, and details (citing HTTP-FLV URL/response detection); show recorded bytes and "press x to stop & save" in the status line, "Recording" in row status, and distinct quit-confirmation wording for normal downloads vs live recordings.
- **Segmented Media scope**: Rename the m3u8 tab and directory to **Segmented Media** (`分段媒体/`) while keeping existing playlist fetch/merge behavior. Do not add continuous HLS live recording in this round—playlists without `#EXT-X-ENDLIST` may save only a snapshot, and docs must not claim HLS live recording support.

## Alternatives Considered

- **Add a new transport `kind=live`**: Separating live state from transport kind lets the Live tab and directory reuse `Live` flags and response verification without duplicating transport pipelines.
- **Detect by `Content-Type` only**: JSON/H5 candidates lack response headers and wouldn't show as live in advance; `.flv` URL heuristics fill the gap and self-correct upon real responses.
- **Default cap (e.g., 30 min / 1 GB)**: User explicitly declined default limits; unexpected truncation is worse than continuous recording.
- **Keep old behavior (treat as regular video)**: Wrong `.mp4` suffix, endless download, and leftover `.part` on quit—the exact bug being solved.
- **Record FLV via FFmpeg**: Direct HTTP streaming needs no external process or FFmpeg dependency; FFmpeg remains scoped to **Segmented Media**.

## Consequences

- `.flv` streams no longer fall into unknown-binary fallback and receive the correct `.flv` extension playable or remuxable with FFmpeg/VLC.
- Because live streams have no length check, long recordings grow continuously on disk; docs and status text must state that `x` stops and saves.
- Stream interruption (`ErrRecordingInterrupted`, best-effort save + error) and save failure (preserve `.part` + surface error) remain strictly distinct and never conflated with cancellation.
- Retry safety relies on candidate-ID `.part` lookup and `FLV` magic detection; unsaved `.part` files from failed saves require manual user recovery while retries pick non-colliding filenames.
- Quit finalization failures cancel auto-exit so errors and `.part` files are never silently dropped.
- Stop/quit flows rely on cancellable `downloadCancel` and `quitAfterDownload` state covered by regression tests.
- `LooksLikeLiveFLV` is heuristic: finite `.flv` files initially appear as **Suspected Live Streams** and reclassify to normal downloads on response verification (keeping `.flv`).
- HLS live streams remain out of scope and must be documented as HTTP-FLV only.

## Implementation Notes (2026-10-25)

- Added dedicated `5 Live` tab (`1 All / 2 Images / 3 Videos / 4 Audio / 5 Live / 6 Segmented`); live candidates appear only in All and Live, **Suspected Live Streams** retain the live label, and confirmed finite FLV files write back via `Store.SetLive` to return to Videos.
- Implemented directory routing per [ADR 0012](0012-per-appid-download-layout.en.md): live recordings to `直播/`, finite FLV to `视频/`, with late-confirmation path and `history.jsonl` updates.
- Implemented recording semantics, stop/interruption commits, non-reuse of unsaved FLV recordings, quit-wait finalization, and error retention with regression tests.
- UI sync: when a candidate moves out of the current tab after response reclassification, selection clears with a prompt to reselect to prevent acting on the wrong item.
- Scope note: continuous HLS (m3u8) live recording remains unsupported; playlists without `#EXT-X-ENDLIST` may merge only a current snapshot into `.mp4`.
