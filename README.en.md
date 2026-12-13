# WeChat Mini Program Media Downloader

[简体中文](README.md) · [Download latest](https://github.com/muzijin701/wx-mini-video/releases/latest)

Capture and save images, videos, and audio from **WeChat Mini Programs** on desktop, with HTTP-FLV live stream recording.

![WeChat Mini Program Media Downloader interface](docs/images/screenshot.png)

## Supported platforms

- Windows x86-64.
- macOS 13+ (Intel and Apple Silicon): unsigned preview. If macOS blocks the first launch, see the [Mac instructions](docs/macos-usage.en.md).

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

### Manual download (unpacked archive)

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

1. Run `wx-mini-video` (or `wxmv`), or open the extracted `wx-mini-video.exe` / `wx-mini-video.app`. In a terminal, use `--help`, `--version`, or `--paths` to inspect usage, version, and file locations, or `--data-dir <path>` to use a different data directory for one run.
2. Follow the first-launch certificate prompts and wait for “代理运行中” (proxy running). Open the Mini Program in desktop WeChat, then select it under “已发现的小程序” (discovered Mini Programs).
3. Return to WeChat and reopen an image or play the video or audio. Select it in the downloader and click “下载” (Download). Check the source yourself when marked with `?` (unconfirmed).
4. Click “打开目录” (Open folder) to find your files. Click “退出” (Quit) or press `Ctrl+Q` when finished to restore the system proxy.

## Data and upgrades

- **Unified Data Directory**: All distribution channels (unpacked archives, install scripts, Scoop, Homebrew, and source runs) store settings, certificates, logs, and default downloads under `~/.wx-mini-video/`, overridable per launch with `--data-dir <path>`. Upgrades only replace the program. Only one instance can run per OS user at a time.
- **Migrating legacy portable `data/`**: The app no longer reads `data/` beside the binary and does not migrate it automatically. If your older copy stored files under `data/`, quit the old version completely, back up both directories if needed, copy `config.json`, `certificates/`, `downloads/`, and `history.jsonl` into `~/.wx-mini-video/`, and verify the new release before deleting the old folder.
- **Automatic config upgrade**: Valid `version: 1` configs upgrade atomically in place to `version: 2` (`appearance` moves into `ui.appearance`) on first normal startup. Relative `download.dir` paths now anchor to the active data directory; change them to absolute paths before upgrading if you want to keep saving to the previous folder.
- Do not share your data directory: `certificates/` contains a private key. Deleting `~/.wx-mini-video/` also deletes default downloads inside it—back up media first.
- **Uninstall and cleanup**: Quit normally (`Ctrl+Q`) first so the system proxy is restored. Run `scoop uninstall muzijin701/wx-mini-video` or `brew uninstall wx-mini-video` for package-manager installs; remove `%LOCALAPPDATA%\Programs\wx-mini-video` (Windows) or `~/.local/share/wx-mini-video`, `~/.local/bin/wx-mini-video`, and `~/.local/bin/wxmv` (macOS) for script installs; or delete the extracted folder for manual downloads. Uninstalling keeps `~/.wx-mini-video/`; to remove all personal data, delete the tool's root certificate from Windows `certmgr.msc` or macOS Keychain Access, back up any downloads, and then delete `~/.wx-mini-video/`.

## FAQ

- **No resources?** Check that the proxy is running, confirm the Mini Program, then reload content in WeChat. Press `Ctrl+R` to retry.
- **Live download never ends?** Stop HTTP-FLV recordings manually to save them. HLS/m3u8 only downloads the current playlist, not a continuous live recording.
- **Network stops working after a crash?** Relaunch the tool, wait for the proxy to run, then press `Ctrl+Q` to quit normally. If restoration fails, choose “重试恢复并退出” (Retry restoration and quit).

[More usage tips and troubleshooting](docs/user-guide.en.md) · [macOS instructions](docs/macos-usage.en.md) · [Development and releases](docs/development.en.md) · [Third-party licenses](THIRD-PARTY-NOTICES.en.md) · [Changelog](CHANGELOG.en.md) · [License](LICENSE)
