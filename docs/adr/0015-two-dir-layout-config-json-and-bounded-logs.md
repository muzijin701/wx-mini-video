# 两目录分离、单一 config.json 与三层有界日志

[English](0015-two-dir-layout-config-json-and-bounded-logs.en.md)

状态：已实施（2026-12-02）。替代 [ADR 0002](0002-portable-runtime-data.md)；修订 [ADR 0005](0005-local-ca-lifecycle.md) 的根证书私钥存放位置、[ADR 0006](0006-macos-portable-distribution.md) 的安装模式布局、[ADR 0007](0007-bundled-ffmpeg.md) 的受管 ffmpeg 存放位置及 [ADR 0012](0012-per-appid-download-layout.md) 的运行时文件留根条款。

数据目录选址以 [ADR 0018](0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.md) 的便携模式锁定规则为准。

## 背景

既有布局将多种角色的文件混杂在三处：

- `wx-mini-video.yaml` 与程序位于同一目录；
- 运行日志、调试日志、`ui.json`、`history.jsonl`、公开证书导出、`.ffmpeg/` 失败日志与**受管 ffmpeg** 全部混在**下载目录**根下；
- Windows 与 macOS 的独立根证书私钥又单独存放在系统缓存/支持目录（Windows 为 `%LOCALAPPDATA%\wx-mini-video\certificates`，macOS 为 `~/Library/Application Support/wx-mini-video/certificates`）。

这种布局使 Scoop、Homebrew 与一键安装脚本难以清晰分离程序与用户数据。特别是 Windows `install.ps1` 默认将程序装入 `%LOCALAPPDATA%\wx-mini-video`，与本机根证书目录路径重叠，升级整目录替换时会误删根证书私钥。同时，配置解析依赖较重的 `spf13/viper`、缺少版本号与未知字段校验且与 `ui.json` 分裂；运行日志与 `--debug` 调试日志没有容量上限与轮转机制，且每次追加都重复开关文件。

## 决策

- **保留 Go 单二进制 TUI 核心**：继续以 Go 单二进制、Bubble Tea TUI 与本地 MITM 代理作为核心架构，不改用 `uv + Python` 重写；仅吸收 `seu-lecture-reserve-http` 的两目录分离、单一 `config.json` 与三层有界日志工程模式。
- **两目录模型与两级数据目录选址**：
  - 对外只区分**程序目录**与**数据目录**。**程序目录**仅存放只读可执行文件、**随包 ffmpeg**（`ffmpeg/`）、`THIRD-PARTY-NOTICES.md` 与 `README.md`。
  - **数据目录**按以下两级顺序解析，两级均不可写时报错退出，不回退系统缓存目录：
    1. **便携模式**：**程序目录**旁存在可写的 `data/` 子目录；
    2. **安装模式**：当前用户主目录下的 `~/.wx-mini-video`（不存在且主目录可写，或已存在且可写）。
  - GitHub Releases **完整包**根目录预置空 `data/` 目录（不再预置配置文件），用户完整解压即默认运行于**便携模式**；一键安装脚本（Windows 默认装入 `%LOCALAPPDATA%\Programs\wx-mini-video`，macOS 默认装入 `~/.local/share/wx-mini-video`）、Scoop 与 Homebrew 在安装时移除 `data/`，进入**安装模式**，升级可直接安全替换**程序目录**而不触碰用户数据（安装脚本同步借鉴 `SHA256SUMS.txt` 校验、安装标记白名单检查与失败回滚）。
- **数据目录内部布局与下载目录收窄**：
  - `<数据目录>/config.json`：唯一配置文件。
  - `<数据目录>/certificates/root-ca.pem`：本工具生成的独立根证书与私钥（**便携模式与安装模式统一存于当前数据目录**，取消此前的本机用户目录私钥例外）；公开证书导出至 `<数据目录>/WxMiniVideoRoot.cer`。
  - **私钥权限降级边界**：在支持权限控制的磁盘上继续拒绝符号链接与非普通文件，并强制设置 Windows NTFS ACL 或 macOS `0600`；若**便携模式**目录位于 FAT32 / exFAT 等不支持权限控制的磁盘导致 ACL 收紧失败，**降级允许继续运行并记录明确告警**，同时在用户文档中警示切勿分享包含 `data/certificates/` 的便携目录。
  - `<数据目录>/logs/`：三层日志目录。
  - `<数据目录>/history.jsonl`：成功下载历史，永久追加，不做轮转删除。
  - `<数据目录>/tools/`：**受管 ffmpeg**（`ffmpeg.exe` / `ffmpeg` 及校验标记）的存放目录，不再写入**下载目录**。
  - **下载目录**：收窄为**仅保存媒体成品及分段临时文件**（保留 [ADR 0012](0012-per-appid-download-layout.md) 的 `<目标 AppID>/<资源分类目录>` 两级分类），默认解析为 `<数据目录>/downloads/`，可通过 `config.json` 的 `download.dir` 自定义覆盖。
- **单一 `config.json` 契约**：
  - 彻底移除 `spf13/viper`、`wx-mini-video.yaml`、`downloads/ui.json` 与 `WX_MINI_VIDEO_CONFIG` 环境变量，改用 Go 标准库 `encoding/json`。
  - 固定 `version: 1`，字段名采用 `snake_case`（如 `download.segment_concurrency`、`proxy.skip_install_root_cert`、`target.app_id`），严格校验取值范围并拒绝未知键与重复键。
  - 将**外观模式**（`appearance`: `"system"` / `"light"` / `"dark"`）合并入 `config.json`，TUI 内切换外观时通过临时文件 + `Sync` + `Rename` 原子写回。
  - 首次启动若 `<数据目录>/config.json` 不存在，自动生成默认配置。
- **三层有界日志**：
  - `logs/app.log`：运行摘要日志（对应 TUI 内日志面板，改用 Go 标准库 `log/slog` 保持文件句柄写入）。
  - `logs/sniffer.jsonl`：仅 `--debug` 开启的结构化 JSONL 嗅探诊断（保持 URL query、Referer 与 Cookie 脱敏）。
  - `logs/ffmpeg/`：失败合并日志，最多保留最近 20 份（超出按修改时间清理）。
  - **零依赖单份 `.prev` 覆盖轮转**：`app.log` 超过 1 MiB、`sniffer.jsonl` 超过 2 MiB 时（启动时与运行期写入跨阈值时均检查）原子覆盖 `.prev` 备份，且拒绝操作符号链接。
- **不兼容旧模式**：
  - 明确**不自动迁移**旧版 `wx-mini-video.yaml`、旧 `downloads/ui.json`、旧 `%LOCALAPPDATA%\wx-mini-video\certificates` / `~/Library/Application Support/wx-mini-video/certificates` 私钥路径及旧 `downloads/` 根目录运行时文件；升级注意事项通过发布说明与文档交代。

## 备选方案

- **用 `uv + Python` 重写全部主程序**：需重写约 1.2 万行 Go 业务与 8 千行测试代码及 `third_party/echo` 代理适配，且会丧失 Go 高吞吐 MITM/流式代理性能、毫秒级冷启动 TUI、交叉编译单二进制与 macOS 极简公证边界；不采用。
- **采用 OS/XDG 多目录规范，或安装模式默认下载至 `~/Downloads/wx-mini-video`**：会重新打散配置、日志、状态与默认下载路径，破坏两目录模型的同构性；TUI 已提供 `Ctrl+O` 一键打开**下载目录**且支持 `download.dir` 自定义，故默认统一放在 `<数据目录>/downloads/`。
- **便携模式继续强制将 CA 私钥留在本机用户目录且 ACL 失败时拒绝启动**：虽更保守，但破坏**便携模式**全数据收拢的预期，也会阻断 U 盘便携运行；改为统一放入**数据目录**并在不支持 ACL 的磁盘降级告警，配合文档风险提示。
- **采用 `config.toml` 或保留 YAML + 独立 `ui.json`**：`config.json` 零外部依赖，且不存在注释丢失顾虑，便于将**外观模式**合并为真正单一的配置源。
- **自动迁移旧配置与旧 CA 私钥**：会引入一次性路径探测与迁移分支，增加测试与维护负担；选择干净切换。
- **引入第三方轮转库（如 `lumberjack`）**：启动检查 + 运行期单份 `.prev` 覆盖轮转无需额外依赖即可保证日志磁盘占用有界。

## 后果

- 彻底消除 `install.ps1` 升级误删本地根证书私钥的缺陷；**便携模式**与**安装模式**的**数据目录**内部结构完全同构，**下载目录**不再混入内部运行文件。
- 可从 `go.mod` 中移除 `spf13/viper` 及其大量间接依赖；所有配置变更与**外观模式**持久化收敛到同一处。
- 老用户升级后须按新 `config.json` 重新设置自定义项，并重新完成一次本地根证书信任安装。
- 实施时需同步改造配置加载、证书路径与权限降级、日志与轮转模块、下载器/ffmpeg 路径、macOS App Translocation 检测（改为检测包内资产/`data/` 而非 `wx-mini-video.yaml`）、打包脚本、包校验脚本、一键安装脚本以及 Scoop/Homebrew 清单与相关文档。
