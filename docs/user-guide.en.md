# More usage tips

[简体中文](user-guide.md) · [Quick start](../README.en.md)

## Select a Mini Program

If you do not know the AppID, use the “已发现的小程序” (discovered Mini Programs) list. If several entries appear, close other Mini Programs, reopen the one you want, and look for the new or updated entry. If you already know the AppID, type it and press `Enter`. Letter keys enter text while the field has focus. The `target.app_id` setting only fills in the field; it does not automatically select a target.

## Save media

- Filter by media type or look in “全部” (All). `✓` identifies a matching source; `?` means the source is unconfirmed.
- Downloads are grouped by AppID and media type. Filenames use the media title when known, or the type, domain, and a short identifier. Live recordings use a timestamp.
- Clicking “下载” (Download) in the Live tab starts the recording. Once the row shows “录制中” (recording) and its size, click Stop or press `x` to save an `.flv`. If the stream disconnects, the app also tries to save what it recorded; retrying does not overwrite an unsaved recording. HLS/m3u8 is under Segmented media and only downloads and merges the current playlist.
- Stop is available only while a task is running and does not stop playback in WeChat or disable discovery. Stopping a regular download keeps unfinished files. An interrupted m3u8 merge may leave an unplayable file. If saving fails, open Logs and keep any files shown in the error message.
- Clear removes entries from the list, not downloaded files. The mouse wheel scrolls without changing your selection. Use the Appearance menu to change color mode.

## Shortcuts

| Action | Keys |
| --- | --- |
| Select and download | `↑/↓`, then `Enter` or `d` |
| Stop downloading or recording | `x` |
| Open downloads | `Ctrl+O` |
| Refresh or retry | `Ctrl+R` |
| Change Mini Program when idle | `s` |
| View details / logs | `i` / `l` |
| Quit and restore the proxy | `Ctrl+Q` |

When quitting during a download or recording, follow the prompt and wait for it to save.

## CLI options

You can pass the following options to `wx-mini-video` (or `wxmv`) in a terminal:

| Option | Purpose |
| --- | --- |
| `-h` / `--help` | Show usage and available options, then exit |
| `-v` / `--version` | Show the app name and version (for example `wx-mini-video 2.0.0`), then exit |
| `--paths` | Print the program directory, data directory, config, logs, and download directory, then exit (read-only) |
| `--data-dir <path>` | Override the data directory for this run (relative paths resolve from your current working directory); works with normal launch or `--paths` |
| `--debug` | Enable sniffer debug logging (`<data>/logs/sniffer.jsonl`) |

## Configuration

Settings live in `config.json` inside your data directory (default `~/.wx-mini-video/config.json`, created automatically as `version: 2` on first launch) and take effect after restarting. Valid `version: 1` configs upgrade automatically in place on normal startup:

| Setting | Default | Description |
| --- | --- | --- |
| `version` | `2` | Independent integer config schema version (`2`) |
| `ui.appearance` | `"system"` | Theme mode: `system` / `light` / `dark` (saved immediately from the UI) |
| `download.dir` | `""` | Custom download folder; empty uses `<data>/downloads`, relative paths anchor to the active data directory, `~/` supported |
| `download.ffmpeg` | `""` | Explicit path to `ffmpeg` (highest priority) |
| `download.mode` | `"auto"` | Concurrent prefetch when segments ≥ 20, otherwise ffmpeg; or `prefetch` / `remote-ffmpeg` |
| `download.segment_concurrency` / `segment_retries` | `6` / `3` | Segment prefetch concurrency (1–64) and retries (0–20) |
| `download.keep_segments` | `false` | Keep segment cache after merging |
| `capture.show_unattributed` | `true` | Show unconfirmed-source media (`?`) |
| `proxy.system` | `true` | Set system proxy on startup and restore on normal exit |
| `proxy.hostname` / `proxy.port` | `"127.0.0.1"` / `2023` | Local proxy listen host and port (1–65535) |
| `proxy.upstream_proxy` | `""` | Upstream proxy URL |
| `target.app_id` | `""` | Pre-fill the target AppID field (does not auto-select on startup) |

## Troubleshooting

| Symptom | What to do |
| --- | --- |
| Network stops working after a crash | Relaunch the tool → wait for “代理运行中” → quit with `Ctrl+Q`; if still blocked, clear the leftover proxy in OS settings |
| Mini Program discovered but not selected | Discovery does not auto-select; pick an item from the list or enter the AppID and press `Enter` |
| Pressing `r` types a letter instead of retrying | While the input box is focused, letter keys type text; press `Tab` to return to the list or `Ctrl+R` to retry |
| Certificate install fails | Confirm UAC/OS authorization, or manually import `<data>/WxMiniVideoRoot.cer` (or visit `http://127.0.0.1:2023/cert` while running) |
| No candidates or missing audio | Check the selected AppID, switch to `1 全部` (All) or `4 音频` (Audio), and replay in WeChat |
| Many unconfirmed (`?`) items | H5/web-view and some CDNs lack attribution headers; list caps at 500 entries and can be cleared with `c` |
| Recording HLS/m3u8 live streams | Continuous HLS recording is not supported; playlists without `#EXT-X-ENDLIST` only save the current snapshot as `.mp4` |
| Live download never ends | HTTP-FLV has no fixed length; press `x` to stop and save `.flv` (disconnects also auto-save) |
| m3u8 prefetch or merge fails | Lower `download.segment_concurrency`, or inspect `<data>/logs/ffmpeg/<id>.log` |
| Missing Chinese characters | Use Windows Terminal with a font that supports Chinese glyphs |
| App reports already running | Only one instance per OS user is allowed; switch to or quit the running window first (`--help`/`--version`/`--paths` always work) |
| Download drive disconnected | Startup still succeeds while blocking download and open-folder actions; reconnect the drive or fix permissions and retry without restarting |
| Malformed `config.json` | Fix the error at the path/line reported in the error message, or rename `config.json` as a backup and restart to regenerate defaults without deleting the data directory |
