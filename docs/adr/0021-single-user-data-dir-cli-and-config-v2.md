# ADR 0021：单一用户数据目录、标准只读 CLI、`config.json` v2 与用户级单实例锁

[English](0021-single-user-data-dir-cli-and-config-v2.en.md)

状态：已采用（2026-12-13）。修订 [ADR 0015](0015-two-dir-layout-config-json-and-bounded-logs.md) 与 [ADR 0018](0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.md) 中的便携模式、配置格式与日志上限约定。

## 背景

此前免安装解压包附带空 `data/` 目录触发便携模式，而包管理器与安装脚本通过删除 `data/` 切换到 `~/.wx-mini-video/`。用户从解压包切换到 Scoop、Homebrew 或安装脚本时会读取另一套配置，显得历史数据丢失；发布包与下游软件源也不得不为删除空目录维护额外逻辑。同时，旧版相对 `download.dir` 基于启动工作目录解析、缺少只读 CLI 查询与用户级防多开锁。

## 决策

- **取消便携模式，统一单一用户数据目录**：免安装解压版、一键脚本版、Scoop/Homebrew 版与源码运行均默认使用 `~/.wx-mini-video/`；发布 ZIP 不再包含 `data/`，手动在程序旁创建 `data/` 亦不改变数据目录。
- **`--data-dir` 与标准只读 CLI**：支持 `--help`/`-h`、`--version`/`-v`（输出 `wx-mini-video <X.Y.Z>`）、`--paths` 及 `--data-dir <路径>`（不增加同类环境变量）。相对 `--data-dir` 基于调用时的工作目录解析，并在 Windows/macOS 终端转交前规范化为绝对路径。所有只读查询均在终端转交与单实例锁之前执行，不创建目录/配置/日志/探测文件，不触发配置升级或权限修改。数据目录拒绝符号链接与 Windows 重解析点，校验失败即退出而不回退默认目录。
- **`config.json` v2 与原地自动升级**：配置格式版本号独立升级为 `version: 2`，将原顶层 `appearance` 迁入 `ui.appearance`。正常启动遇到 `version: 1` 时按旧版结构严格校验，在内存中转换为 `version: 2` 并校验后直接原子替换原文件（不生成备份文件）；`version: 2` 直接读取不重写；更高未知版本拒绝启动并保留原文件。相对 `download.dir` 统一锚定到当前数据目录；下载目录所在磁盘暂时不可用时照常启动，仅阻断下载/打开目录操作并在恢复后可直接重试。
- **权限、1 MiB 统一日志与用户级单实例锁**：macOS/Linux 数据目录与敏感子目录使用 `0700`，配置与日志使用 `0600`，并在正常启动时收紧已有敏感文件权限（不跟随链接、不递归用户下载目录）；Windows 依托用户主目录隔离，`--data-dir` 位于主目录外时发出提醒，根证书继续保留专用 ACL 收紧。`app.log` 与 `sniffer.jsonl` 统一在运行期按 1 MiB 原子轮换为单份 `.prev`（补齐重解析点检查与 Windows 短暂占用重试）；`logs/ffmpeg/` 仍保留最近 20 份。同一系统用户通过操作系统级锁限制单实例（Windows `Local\wx-mini-video-instance` 命名互斥体、macOS `$TMPDIR` 用户隔离 `flock`），不触碰 `~/.wx-mini-video/`。
- **不自动迁移旧版 `data/`**：旧版程序旁的 `data/` 由用户按文档备份后手动复制到 `~/.wx-mini-video/`。

## 后果

- 切换安装渠道或移动程序目录不再丢失配置、根证书与下载历史；发布包、安装脚本与下游软件源不再维护删除空 `data/` 的分支。
- 曾使用便携 `data/` 或相对 `download.dir` 的老用户在升级到 `v2.0.0` 时需按更新日志完成一次性核对或搬迁。
