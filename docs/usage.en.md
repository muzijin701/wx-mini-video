# More usage tips

[Quick start](../README.en.md) · [简体中文](usage.md)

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

When quitting during a download or recording, follow the prompt and wait for it to save. For more, see the [troubleshooting guide (Chinese)](guide.md#排障).
