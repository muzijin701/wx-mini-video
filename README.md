# 微信小程序媒体下载器

把**电脑版微信小程序**里加载的图片、视频和音频保存到电脑，也支持部分直播录制。

[下载最新版](https://github.com/muzijin701/wx-mini-video/releases/latest) · [English](https://github.com/muzijin701/wx-mini-video/blob/main/README.en.md)

## 安装与下载

### 包管理器（推荐）

- **Windows (Scoop)**：
  ```powershell
  scoop bucket add muzijin701 https://github.com/muzijin701/scoop-bucket
  scoop install muzijin701/wx-mini-video
  ```
- **macOS (Homebrew，测试版)**：
  ```sh
  brew tap muzijin701/tap
  brew install wx-mini-video
  ```

### 一键安装脚本

- **Windows (PowerShell)**：
  ```powershell
  irm https://raw.githubusercontent.com/muzijin701/wx-mini-video/main/install.ps1 | iex
  ```
- **macOS**：
  ```sh
  curl -fsSL https://raw.githubusercontent.com/muzijin701/wx-mini-video/main/install.sh | sh
  ```

安装后可在终端直接输入 `wx-mini-video` 或短命令别名 **`wxmv`** 启动（复用当前终端与窗口大小；程序目录与数据分离，配置、证书、日志与默认下载保存在 `~/.wx-mini-video/`）。

### 手动下载完整包

| 你的电脑 | 下载哪个文件 |
| --- | --- |
| Windows 64 位（x86-64） | `wx-mini-video-<版本>-windows-x86_64.zip` |
| macOS 13 及以上，Intel 或 Apple Silicon | `wx-mini-video-<版本>-macos-universal-unsigned.zip` |

在最新 Release 的附件中选择对应平台的 ZIP，并完整解压到单独的目录。新版 ZIP 将程序、`data/`、`ffmpeg/` 与说明文件直接放在压缩包根目录，合并媒体所需的工具已随包附带。

程序旁存在 `data/` 时锁定便携模式。若 `data/` 不可写、是普通文件、符号链接或 Windows 目录联接，启动会报错。安装模式仅在程序旁没有 `data/` 时使用 `~/.wx-mini-video/`。

Mac 版仍在测试，首次打开可能受到系统拦截，请参照 [Mac 使用说明](https://github.com/muzijin701/wx-mini-video/blob/main/docs/macos-usage.md)。

**从 v0.2.1 或更早版本升级。** 升级前备份旧配置和下载文件。旧 YAML、外观设置、下载目录和根证书不会自动迁移。首次启动后，在新生成的 `config.json` 中重新设置自定义选项，并按程序提示重新信任本机根证书。

## 4 步开始使用

### 1. 打开程序

Windows 双击解压后的 `wx-mini-video.exe`；Mac 双击 `wx-mini-video.app`，保留解压出来的整个文件夹。

程序会自动开始发现小程序。首次使用时，按程序提示完成证书安装授权；这是识别微信加载内容所需的设置。等界面显示“代理运行中”再继续。

### 2. 选择要下载的小程序

在**电脑版微信**中打开目标小程序，然后点击程序“已发现的小程序”列表中对应的一项。

- 不知道 AppID 也没关系，先等程序发现即可。AppID 就是小程序的编号；如果已捕捉到访问域名，列表旁也会附带域名提示，方便分辨。
- 列表有多项时，先关闭其他小程序，再重新打开目标小程序，观察新出现或最近更新的编号。
- 已经知道 AppID，可以直接输入，再按 `Enter` 确认。

### 3. 重新打开内容，点击下载

确认小程序后，**回到微信重新打开图片，或播放视频、音频**，让内容出现在资源列表中。

点击想保存的一行，再点“下载”。可以用“图片、视频、音频”等标签筛选；不确定时先看“全部”。

`✓` 表示来源与所选小程序匹配；`?` 表示来源还未确认，下载前请核对内容。

![Windows 版界面截图](https://raw.githubusercontent.com/muzijin701/wx-mini-video/main/docs/images/screenshot.png)

### 4. 打开文件夹，正常退出

点“打开目录”查看文件。默认保存在数据目录下的 `downloads` 文件夹（便携解压包为程序旁的 `data/downloads`，脚本或包管理器安装版为 `~/.wx-mini-video/downloads`），按**小程序编号 → 图片、视频等类型**分类存放；识别到资源名称时会直接用作文件名前缀，未识别到名称时使用类型、域名与短编号（仅直播录制保留时间戳）。

用完点右下角“退出”，或按 `Ctrl+Q`，让程序恢复原来的系统代理设置。下载或录制中退出时，请按提示确认并等待保存完成。

> **安全提醒：** 本地根证书与私钥保存在数据目录的 `certificates/` 中，请勿将包含 `data/certificates/` 的便携目录直接压缩分享给他人。

## 录制直播

在“直播”标签中选择资源，点“下载”开始录制；想结束时点“停止”或按 `x`，已录内容会保存为 `.flv` 文件。

**列表里出现直播资源，并不代表已经开始录制。** 开始后，资源状态会显示“录制中”，下方显示已录大小。

直播不会像普通视频一样自动下载完。**目前仅支持 HTTP-FLV 直播录制；m3u8/HLS 直播不能持续录制。** m3u8 资源在“分段媒体”中，按当前播放列表下载并合并。

## 常用操作

主要操作都可以点击按钮，也可以使用快捷键。

| 想做什么 | 按键 |
| --- | --- |
| 选择资源、下载 | `↑/↓`，然后 `Enter` 或 `d` |
| 停止下载或录制 | `x` |
| 打开下载目录 | `Ctrl+O` |
| 刷新或重试启动 | `Ctrl+R` |
| 更换小程序 | `s`（下载或录制中不可用） |
| 查看详情 / 日志 | `i` / `l` |
| 退出 | `Ctrl+Q` |

**“停止 · x”只在下载或录制进行中启用，未开始或已完成时禁用，这是正常状态。** 它适用于图片、视频、音频和分段媒体下载，也适用于直播录制；小文件可能很快下载完，来不及点击。它不会停止微信播放或关闭自动发现。

普通下载停止后保留未完成文件；m3u8 合并中止后的文件可能无法播放，不能当作下载完成。直播停止后保存已录内容。

鼠标滚轮只滚动资源列表，不改变选中项。“清空”只清理列表，**不会删除已下载文件**。输入 AppID 时，字母按文本输入，退出请用 `Ctrl+Q`。

## 遇到问题

| 问题 | 先这样试 |
| --- | --- |
| 没发现小程序，或列表没有内容 | 确认显示“代理运行中”，重新打开微信里的小程序；选定后再打开图片或播放音视频。仍没有内容，按 `Ctrl+R` 重试。 |
| 直播一直没有下载完 | 点“停止”保存录制；直播需要手动结束。没有任务时，停止按钮呈灰色。 |
| 下载或保存失败 | 点“日志”查看原因。若提示文件已保留，按提示位置找到文件，暂时不要删除；更多方法见下方排障指南。 |
| 意外关闭后网络不正常 | 重新运行程序，等“代理运行中”出现后，用 `Ctrl+Q` 正常退出；恢复失败时点“重试恢复并退出”。 |

通过包管理器或一键脚本安装时，升级会自动替换程序目录而不触碰 `~/.wx-mini-video/` 中的配置、证书与下载数据。使用手动下载的完整包升级前，请先退出旧程序并保留自己的 `data/` 文件夹。

[详细排障与配置](https://github.com/muzijin701/wx-mini-video/blob/main/docs/guide.md#排障) · [版本与更新说明](https://github.com/muzijin701/wx-mini-video/releases) · [第三方组件与许可](THIRD-PARTY-NOTICES.md)

仅保存你有权获取的内容，并遵守相关法律和平台规则。
