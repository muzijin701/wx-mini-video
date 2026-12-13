# 架构与维护指南

[English](architecture.en.md)

快速上手见 [README.md](../README.md)、[进阶操作与排错](user-guide.md) 和 [macOS 使用说明](macos-usage.md)。维护参考见 [领域术语](../GLOSSARY.md)、[架构决策](adr/) 和 [更新日志](../CHANGELOG.md)。

## 架构与目录

单二进制 Go TUI（Bubble Tea + 自研标准库本地代理），Windows 优先并支持 macOS 未签名测试版。

| 路径 | 职责 |
| --- | --- |
| `main.go`、`internal/system/` | 启动入口、标准只读 CLI（`--help`/`--version`/`--paths`/`--data-dir`）、终端复用与转交（保留相对 `--data-dir` 基准）、用户级单实例锁、系统代理与进程管理 |
| `internal/config/` | 单一用户数据目录解析（默认 `~/.wx-mini-video/`、`--data-dir` 覆盖）、`config.json` v2 严格校验与 v1→v2 原地升级、原子写回（含 Windows 重解析点检查与重试）与权限加固 |
| `internal/logging/` | 三层有界日志（`app.log` 与 `sniffer.jsonl` 统一按 1 MiB 覆盖单份 `.prev`、`logs/ffmpeg/` 保留 20 份） |
| `internal/certificate/` | 根证书生成/复用、指纹信任检查、ACL 权限收紧与不支持磁盘降级告警、旧共享证书清理 |
| `internal/app/` | 代理、目标、候选、下载器与日志器编排；下载阶段直播状态回写 |
| `internal/tui/` | 单主界面（目标选择区 / 目标条 / 分类 / 1 行扁平操作按钮栏 / 表格）、外观下拉与鼠标命中 |
| `internal/tui/ui/` | 外观模式解析（`config.json`）、系统明暗、紫调扁平色板、断点与显示宽度 |
| `internal/tui/logo/` | Sixel/Kitty 能力探测与编码、Sixel 覆写清区、512×512 双主题个人紫色狸花猫圆角外框全身图标（失败降级纯文字） |
| `internal/localproxy/`、`internal/localproxy/controller/` | HTTP/HTTPS 流式转发、叶证书签发、WebSocket 透传与系统代理生命周期 |
| `internal/sniffer/` | 来源过滤、业务域名统计、媒体与 HTTP-FLV 直播识别、`Content-Disposition`/H5 标题提取、播放列表缓存 |
| `internal/miniprogram/` | 目标、已发现列表（附业务域名提示）、候选存储、扩展 JSON 标题提取、六分类与资源类型目录 |
| `internal/minidownload/` | 直链/分段媒体/HTTP-FLV 直播录制、带真实标题的文件命名、按最终类型归档与晚修正 |
| `scripts/windows/` | `build.bat`、Windows ffmpeg 获取、包校验与 `.syso` 图标资源生成（`genicon/`） |
| `scripts/macos/` | macOS 通用包构建、`Info.plist`、权限、`sign-macos.sh` 与 `verify-macos.py` |
| `scripts/ffmpeg/` | 固定源码自建 LGPLv3 ffmpeg 脚本、样片验证、`release-ffmpeg-baseline.json` 与 `verify-release-sources.py` |
| `scripts/release/`、`.github/workflows/release.yml` | 标签驱动发版，负责一致性和防覆盖校验、校验并搬运基线自建 ffmpeg 与对应源码、生成 `SHA256SUMS.txt` 和溯源证明，以及从根目录双语 `CHANGELOG` 自动提取发布说明 |

核心边界遵循已记录的 ADR：

- **单一用户数据目录与单实例锁**：取消便携 `data/` 模式，所有分发渠道统一默认使用 `~/.wx-mini-video/`，仅支持 `--data-dir <路径>` 覆盖（不设同类环境变量）。拒绝符号链接与 Windows 重解析点，校验失败即退出而不回退默认目录。同一系统用户通过操作系统级锁限制单实例（Windows `Local\wx-mini-video-instance` 命名互斥体、macOS `$TMPDIR` 用户隔离 `flock`），不触碰 `~/.wx-mini-video/`；只读 CLI 查询在终端转交与实例锁前完成且不写盘。见 [ADR 0021](adr/0021-single-user-data-dir-cli-and-config-v2.md)（修订 [ADR 0015](adr/0015-two-dir-layout-config-json-and-bounded-logs.md) 与 [ADR 0018](adr/0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.md)）。
- **启动与权限**：Windows 命令行启动一律复用当前终端并继承窗口尺寸，仅双击 `.exe` 落入独占传统 `conhost.exe` 时才转交 Windows Terminal（[ADR 0016](adr/0016-windows-terminal-reuse.md)）；主程序以当前用户运行并写入 `HKCU` 代理，仅证书操作触发 UAC（[ADR 0009](adr/0009-user-scoped-windows-runtime.md)）；macOS 通过系统授权管理活动网络服务代理并将证书写入当前用户钥匙串（[ADR 0006](adr/0006-macos-portable-distribution.md)）。
- **本地代理**：媒体流直接转发，按需旁路采集指定响应体，每份最多 4 MiB。证书签发、连接关闭与许可切换见 [ADR 0020](adr/0020-native-local-proxy-and-clean-room-mit.md)。
- **发现与严格归属**：启动即自动代理并持续发现（`target.app_id` 仅预填输入框），只有能从 `servicewechat.com/<AppID>/<版本>/page-frame.html` 解析出匹配 AppID 的资源才是目标候选，其余媒体按 `?` 归入来源未确认（[ADR 0008](adr/0008-target-attribution.md)）。
- **UI、分类与标题命名**：固定 `1 全部 / 2 图片 / 3 视频 / 4 音频 / 5 直播 / 6 分段媒体` 六页签，HTTP-FLV 持续录制可随时按 `x` 停止或断流提交为 `.flv`（不支持 HLS 直播录制，见 [ADR 0013](adr/0013-live-stream-recording.md)）；下载目录仅保存媒体成品与分段临时文件，按 `<下载目录>/<目标 AppID>/{图片,视频,音频,直播,分段媒体,其他}` 隔离，优先使用真实资源标题命名，完整策略见 [ADR 0011](adr/0011-single-main-surface-ui.md)、[ADR 0012](adr/0012-per-appid-download-layout.md)、[ADR 0014](adr/0014-purple-flat-ui-and-readable-names.md)。

## 配置、日志与证书

所有全局配置与外观偏好统一保存在 `<数据目录>/config.json`。首次启动若尚无 `config.json` 会自动生成 `version: 2` 默认配置；正常启动遇到合法的旧版 `version: 1` 时会严格校验并原地原子升级为 `version: 2`（不生成备份文件）；`version: 2` 直接读取不重写；更高未知版本拒绝启动并保留原文件。解析严格拒绝未知字段、重复键与非法取值，修改后重启生效（界面切换外观会原子写回 `ui.appearance`）。

| 配置 | 默认值 | 含义 |
| --- | --- | --- |
| `version` | `2` | 独立整数配置格式版本，当前为 `2`（兼容自动升级 `1`） |
| `ui.appearance` | `"system"` | 外观模式：`system` / `light` / `dark`（界面切换即时原子写回） |
| `download.dir` | `""` | 留空时使用 `<数据目录>/downloads`；相对路径锚定到当前数据目录；支持 `~/` 展开 |
| `download.ffmpeg` | `""` | 显式 ffmpeg 路径，优先级最高；旧值 `ffmpeg` 视为空，不查 PATH |
| `download.mode` | `"auto"` | 分片 ≥20 时并发预取，否则由 ffmpeg 经本地随机入口拉取；可选 `prefetch` / `remote-ffmpeg` |
| `download.segment_concurrency` / `segment_retries` | `6` / `3` | 预取并发数（1–64）与重试次数（0–20） |
| `download.keep_segments` | `false` | 合并成功后是否保留分片缓存 |
| `capture.show_unattributed` | `true` | 是否收集并显示来源未确认媒体 |
| `proxy.system` | `true` | 启动时设置、退出时恢复 Windows/macOS 系统代理 |
| `proxy.hostname` / `proxy.port` | `"127.0.0.1"` / `2023` | 本地监听地址与端口（1–65535） |
| `proxy.skip_install_root_cert` | `false` | 跳过根证书及旧共享证书检查安装；本地证书生成与导出仍执行 |
| `proxy.upstream_proxy` | `""` | 上游代理地址 |
| `target.app_id` | `""` | 目标选择区输入框预填值；启动不自动确认 |
| `cert.file` / `cert.key` | `""` / `""` | 成对配置的 PEM 证书与私钥；优先于自动生成证书 |

- **ffmpeg 优先级**：`download.ffmpeg` > 随包 ffmpeg（Windows `<程序目录>\ffmpeg\ffmpeg.exe`，macOS `<程序目录>/ffmpeg/ffmpeg-amd64|arm64`）> `<数据目录>/tools/` 受管下载兜底（[ADR 0007](adr/0007-bundled-ffmpeg.md)、[ADR 0010](adr/0010-source-built-ffmpeg.md)、[ADR 0015](adr/0015-two-dir-layout-config-json-and-bounded-logs.md)）。
- **独立根证书与权限保护**：根证书保存在 `<数据目录>/certificates/root-ca.pem`（公开导出证书位于 `<数据目录>/WxMiniVideoRoot.cer`），启动前若发现旧共享证书指纹 `D70CD039051F77C30673B8209FC15EFA650ED52C` 会提示清理（[ADR 0005](adr/0005-local-ca-lifecycle.md)、[ADR 0021](adr/0021-single-user-data-dir-cli-and-config-v2.md)）。macOS/Linux 使用 `0700`/`0600` 并在正常启动时收紧自有敏感文件权限（不跟随链接、不递归下载目录）；Windows 依托用户主目录隔离（`--data-dir` 位于主目录外时提示自查权限），并对根证书目录与私钥保留专用 ACL 收紧（非 ACL 磁盘降级告警）。**切勿将包含 `certificates/` 的数据目录分享给他人**。
- **三层有界日志与历史**：`logs/app.log` 与 `logs/sniffer.jsonl`（仅 `--debug` 或 `WX_MINI_VIDEO_DEBUG=1` 开启）统一在运行期按 1 MiB 原子轮换为单份 `.prev`（补齐重解析点检查与 Windows 占用重试；TUI 运行时接管 Go 标准日志，仅将脱敏摘要写入 `app.log`）；`logs/ffmpeg/<候选ID>.log`（最多保留最近 20 份）及 `<数据目录>/history.jsonl`（永久追加成功下载记录）。

## 排障

面向普通用户的配置说明与排障表格已迁移至[进阶操作与排错](user-guide.md#排障)。

## 开发验证与分发

构建、校验与发布命令统一见 [开发与发布](development.md)。
