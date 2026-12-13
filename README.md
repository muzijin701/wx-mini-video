# 微信小程序媒体下载器

[English](README.en.md) · [下载最新版](https://github.com/muzijin701/wx-mini-video/releases/latest)

抓包保存**电脑版微信小程序**中的图片、视频和音频，并支持录制 HTTP-FLV 直播。

![微信小程序媒体下载器界面](docs/images/screenshot.png)

## 支持的平台

- Windows x86-64。
- macOS 13+（Intel / Apple Silicon）：未签名测试版，首次启动可能被系统拦截，见 [macOS 使用说明](docs/macos-usage.md)。

## 安装

### 包管理器（推荐）

Windows：

```powershell
scoop bucket add muzijin701 https://github.com/muzijin701/scoop-bucket
scoop install muzijin701/wx-mini-video
```

macOS：

```sh
brew tap muzijin701/tap
brew install wx-mini-video
```

### 手动下载（免安装版）

从 [Release 附件](https://github.com/muzijin701/wx-mini-video/releases/latest) 选对应的 ZIP，完整解压到单独的目录。可用同页的 `SHA256SUMS.txt` 核对下载。

| 平台 | 文件名 | 解压后打开 |
| --- | --- | --- |
| Windows x86-64 | `wx-mini-video-<版本>-windows-x86_64.zip` | `wx-mini-video.exe` |
| macOS 通用（未签名） | `wx-mini-video-<版本>-macos-universal-unsigned.zip` | `wx-mini-video.app` |

### 一键脚本（备选）

Windows（PowerShell）：

```powershell
irm https://raw.githubusercontent.com/muzijin701/wx-mini-video/main/install.ps1 | iex
```

macOS：

```sh
curl -fsSL https://raw.githubusercontent.com/muzijin701/wx-mini-video/main/install.sh | sh
```

脚本使用同一份 Release 压缩包；缺少校验文件或 SHA-256 不匹配时停止安装。

## 第一次使用

1. 安装版运行 `wx-mini-video`（或 `wxmv`）；免安装版打开解压目录里的 `wx-mini-video.exe` 或 `wx-mini-video.app`。可在终端使用 `--help`、`--version`、`--paths` 查看帮助、版本和文件位置，或用 `--data-dir <路径>` 临时切换数据目录。
2. 首次启动按提示授权本机证书，等界面显示「代理运行中」。在电脑版微信打开目标小程序，在「已发现的小程序」列表选中它。
3. 回到微信重新打开图片或播放音视频，回到工具选中资源并点「下载」。`?` 表示来源未确认，请先核对。
4. 点「打开目录」查看下载。用完点「退出」或按 `Ctrl+Q`，让程序恢复系统代理。

## 数据与升级

- **统一数据目录**：所有安装方式（免安装版、一键脚本、Scoop、Homebrew 与源码运行）默认都将设置、证书、日志与默认下载保存在 `~/.wx-mini-video/`，仅可通过 `--data-dir <路径>` 覆盖；升级只替换程序，不覆盖个人数据。同一系统用户同时只能运行一个实例。
- **从旧版便携 `data/` 升级**：新版不再识别程序旁的 `data/`，也不会自动搬移旧数据。若旧版数据在程序目录的 `data/` 中，请先完全退出旧版并分别备份，将 `config.json`、`certificates/`、`downloads/`、`history.jsonl` 复制到 `~/.wx-mini-video/`，确认新版运行正常后再决定是否删除旧程序目录。
- **配置自动升级**：原 `version: 1` 的 `config.json` 会在首次正常启动时自动原地升级为 `version: 2`（`appearance` 移入 `ui.appearance`）；若曾配置相对路径 `download.dir`，新版改为相对当前数据目录解析，需保持原位置请先改为完整路径。
- `certificates/` 含本机私钥，请勿连同数据目录一起分享。删除整个 `~/.wx-mini-video/` 也会删除其中的默认下载内容，清理前请先备份。
- **卸载与清理**：先正常退出（`Ctrl+Q`）以恢复系统代理。包管理器版运行 `scoop uninstall muzijin701/wx-mini-video` 或 `brew uninstall wx-mini-video`；一键脚本版删除 `%LOCALAPPDATA%\Programs\wx-mini-video`（Windows）或 `~/.local/share/wx-mini-video`、`~/.local/bin/wx-mini-video` 与 `~/.local/bin/wxmv`（macOS）；免安装版直接删除解压目录。卸载默认保留 `~/.wx-mini-video/`；如需彻底清理，请在系统证书管理（Windows `certmgr.msc` / macOS 钥匙串访问）中删除本工具的根证书，并确认已备份视频后再删除 `~/.wx-mini-video/`。

## 常见问题

- **找不到资源？** 确认代理在运行、目标小程序已选定，回微信重放；按 `Ctrl+R` 可重试。
- **直播一直没结束？** HTTP-FLV 要手动点「停止」保存；HLS/m3u8 只下载当前播放列表，不能持续录制。
- **异常退出后不能上网？** 重开工具，等代理运行后用 `Ctrl+Q` 正常退出；恢复失败时选「重试恢复并退出」。

[进阶操作与排错](docs/user-guide.md) · [macOS 说明](docs/macos-usage.md) · [开发与发布](docs/development.md) · [第三方组件与许可](THIRD-PARTY-NOTICES.md) · [更新日志](CHANGELOG.md) · [许可证](LICENSE)
