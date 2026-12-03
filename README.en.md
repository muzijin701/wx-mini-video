# WeChat Mini Program Media Downloader

Save images, video, and audio loaded by **Mini Programs in desktop WeChat**, or record HTTP-FLV live streams. Only save content you have permission to access, and follow applicable laws and platform rules.

[Download latest](https://github.com/muzijin701/wx-mini-video/releases/latest) · [简体中文](https://github.com/muzijin701/wx-mini-video/blob/main/README.md)

## Supported platforms

- Windows x86-64.
- macOS 13+ (Intel and Apple Silicon): unsigned preview. If macOS blocks the first launch, see the [Mac instructions (Chinese)](https://github.com/muzijin701/wx-mini-video/blob/main/docs/macos-usage.md).

## Install

### Package manager (recommended)

Windows:

```powershell
scoop bucket add muzijin701 https://github.com/muzijin701/scoop-bucket
scoop install muzijin701/wx-mini-video
```

macOS:

```sh
brew tap muzijin701/tap
brew install wx-mini-video
```

### Manual download (portable)

Download your ZIP from the [Release assets](https://github.com/muzijin701/wx-mini-video/releases/latest) and extract everything into a dedicated folder. Use `SHA256SUMS.txt` from the same page to check your download.

- Windows: `wx-mini-video-<version>-windows-x86_64.zip`
- macOS: `wx-mini-video-<version>-macos-universal-unsigned.zip`

### Install script (alternative)

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/muzijin701/wx-mini-video/main/install.ps1 | iex
```

macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/muzijin701/wx-mini-video/main/install.sh | sh
```

The scripts use the same Release ZIP and stop if the checksum file is missing or the SHA-256 does not match.

## First use

The interface is currently in Chinese.

1. For an installed copy, run `wx-mini-video` (or `wxmv`). For a portable copy, open the extracted `wx-mini-video.exe` or `wx-mini-video.app`.
2. Follow the first-launch certificate prompts and wait for “代理运行中” (proxy running). Open the Mini Program in desktop WeChat, then select it under “已发现的小程序” (discovered Mini Programs).
3. Return to WeChat and reopen an image or play the video or audio. Select it in the downloader and click “下载” (Download). Check the source yourself when marked with `?` (unconfirmed).
4. Click “打开目录” (Open folder) to find your files. Click “退出” (Quit) or press `Ctrl+Q` when finished to restore the system proxy.

## Data and upgrades

- Installed copies keep settings, certificates, logs, and the default downloads folder under `~/.wx-mini-video/`. Upgrades only replace the program.
- Portable copies use `data/` next to the program and save downloads to `data/downloads/` by default. Quit the old version and keep your original `data/` when upgrading. Startup stops if `data/` is not a writable, ordinary directory; it does not switch to installed mode.
- From v0.2.1 or earlier, back up your old settings and downloads first. Old YAML, appearance settings, download paths, and root certificates are not migrated. Trust the new certificate when prompted and reapply settings in the new `config.json`.
- Do not share your data directory: `certificates/` contains a private key.

## FAQ

- **No resources?** Check that the proxy is running, confirm the Mini Program, then reload content in WeChat. Press `Ctrl+R` to retry.
- **Live download never ends?** Stop HTTP-FLV recordings manually to save them. HLS/m3u8 only downloads the current playlist, not a continuous live recording.
- **Network stops working after a crash?** Relaunch the tool, wait for the proxy to run, then press `Ctrl+Q` to quit normally. If restoration fails, choose “重试恢复并退出” (Retry restoration and quit).

[More usage tips](https://github.com/muzijin701/wx-mini-video/blob/main/docs/usage.en.md) · [Configuration, troubleshooting, and maintenance (Chinese)](https://github.com/muzijin701/wx-mini-video/blob/main/docs/guide.md) · [Third-party licenses](THIRD-PARTY-NOTICES.md)
