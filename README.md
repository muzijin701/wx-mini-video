# 微信小程序媒体下载器

保存**电脑版微信小程序**加载的图片、视频和音频，也可录制 HTTP-FLV 直播。仅保存你有权获取的内容，并遵守适用法律和平台规则。

[下载最新版](https://github.com/muzijin701/wx-mini-video/releases/latest) · [English](https://github.com/muzijin701/wx-mini-video/blob/main/README.en.md)

## 支持的平台

- Windows x86-64。
- macOS 13+（Intel / Apple Silicon）：未签名测试版，首次启动可能被系统拦截，见 [macOS 使用说明](https://github.com/muzijin701/wx-mini-video/blob/main/docs/macos-usage.md)。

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

### 手动下载（便携版）

从 [Release 附件](https://github.com/muzijin701/wx-mini-video/releases/latest) 选对应的 ZIP，完整解压到单独的目录。可用同页的 `SHA256SUMS.txt` 核对下载。

- Windows：`wx-mini-video-<版本>-windows-x86_64.zip`
- macOS：`wx-mini-video-<版本>-macos-universal-unsigned.zip`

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

1. 安装版运行 `wx-mini-video`（或 `wxmv`）；便携版打开解压目录里的 `wx-mini-video.exe` 或 `wx-mini-video.app`。
2. 首次启动按提示授权本机证书，等界面显示「代理运行中」。在电脑版微信打开目标小程序，在「已发现的小程序」列表选中它。
3. 回到微信重新打开图片或播放音视频，回到工具选中资源并点「下载」。`?` 表示来源未确认，请先核对。
4. 点「打开目录」查看下载。用完点「退出」或按 `Ctrl+Q`，让程序恢复系统代理。

## 数据与升级

- 安装版：设置、证书、日志和默认下载位于 `~/.wx-mini-video/`，升级只替换程序。
- 便携版：数据在程序旁的 `data/`，默认下载在 `data/downloads/`。升级前退出旧版并保留原有 `data/`。目录不是可写的普通目录时，程序会报错，不会切换到安装模式。
- 从 v0.2.1 或更早版本升级：先备份旧设置和下载；旧 YAML、外观、下载目录和根证书不会自动迁移。按提示信任新证书，在新生成的 `config.json` 中重新设置。
- `certificates/` 含本机私钥，请勿连同数据目录一起分享。

## 常见问题

- **找不到资源？** 确认代理在运行、目标小程序已选定，回微信重放；按 `Ctrl+R` 可重试。
- **直播一直没结束？** HTTP-FLV 要手动点「停止」保存；HLS/m3u8 只下载当前播放列表，不能持续录制。
- **异常退出后不能上网？** 重开工具，等代理运行后用 `Ctrl+Q` 正常退出；恢复失败时选「重试恢复并退出」。

[进阶操作](https://github.com/muzijin701/wx-mini-video/blob/main/docs/usage.md) · [配置、排障和维护](https://github.com/muzijin701/wx-mini-video/blob/main/docs/guide.md) · [第三方组件与许可](THIRD-PARTY-NOTICES.md)
