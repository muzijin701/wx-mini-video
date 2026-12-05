# WeChat Mini Program Media Downloader

Capture and save images, videos, and audio from **WeChat Mini Programs** on desktop, with HTTP-FLV live stream recording.

[Download latest](https://github.com/muzijin701/wx-mini-video/releases/latest) · [简体中文](https://github.com/muzijin701/wx-mini-video/blob/main/README.md)

![WeChat Mini Program Media Downloader interface](https://raw.githubusercontent.com/muzijin701/wx-mini-video/main/docs/images/screenshot.png)

## Supported platforms

- Windows x86-64.
- macOS 13+ (Intel and Apple Silicon): unsigned preview. If macOS blocks the first launch, see the [Mac instructions](https://github.com/muzijin701/wx-mini-video/blob/main/docs/macos-usage.en.md).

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

| Platform | Archive | Open after extraction |
| --- | --- | --- |
| Windows x86-64 | `wx-mini-video-<version>-windows-x86_64.zip` | `wx-mini-video.exe` |
| macOS universal (unsigned) | `wx-mini-video-<version>-macos-universal-unsigned.zip` | `wx-mini-video.app` |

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
- Portable copies store data in a writable `data/` folder next to the program, with downloads saved to `data/downloads/` by default. Quit the old version and keep your original `data/` when upgrading.
- From v0.2.1 or earlier, back up your old settings and downloads first. Old YAML, appearance settings, download paths, and root certificates are not migrated. Trust the new certificate when prompted and reapply settings in the new `config.json`.
- Do not share your data directory: `certificates/` contains a private key.
- **Uninstall and cleanup**: Quit normally (`Ctrl+Q`) first so the system proxy is restored. Run `scoop uninstall muzijin701/wx-mini-video` or `brew uninstall wx-mini-video` for package-manager installs; remove `%LOCALAPPDATA%\Programs\wx-mini-video` (Windows) or `~/.local/share/wx-mini-video` and `~/.local/bin/wx*` (macOS) for script installs; or delete the extracted folder for portable copies. You can also remove the tool's root certificate from Windows `certmgr.msc` or macOS Keychain Access, then delete `~/.wx-mini-video/` if no longer needed.

## FAQ

- **No resources?** Check that the proxy is running, confirm the Mini Program, then reload content in WeChat. Press `Ctrl+R` to retry.
- **Live download never ends?** Stop HTTP-FLV recordings manually to save them. HLS/m3u8 only downloads the current playlist, not a continuous live recording.
- **Network stops working after a crash?** Relaunch the tool, wait for the proxy to run, then press `Ctrl+Q` to quit normally. If restoration fails, choose “重试恢复并退出” (Retry restoration and quit).

[More usage tips and troubleshooting](https://github.com/muzijin701/wx-mini-video/blob/main/docs/usage.en.md) · [macOS instructions](https://github.com/muzijin701/wx-mini-video/blob/main/docs/macos-usage.en.md) · [Third-party licenses](THIRD-PARTY-NOTICES.md)
