# 更新日志

[English](CHANGELOG.en.md)

## v1.0.1 (2026-12-06)

- 修复 Go HTTP 底层诊断日志直接输出到全屏终端导致界面刷花的问题；TUI 运行期间仅将脱敏后的异常摘要写入轮转日志 `logs/app.log`。

## v1.0.0 (2026-12-06)

### 重大架构与许可变更

- **自研本地代理与洁净室 MIT 重建**：移除本地 `third_party/echo/` 与 `github.com/ltaoo/echo` 依赖，改为纯 Go 标准库本地代理（`internal/localproxy/`）与独立媒体嗅探（`internal/sniffer/`）；Go 模块路径统一为 `github.com/muzijin701/wx-mini-video`。自 `v1.0.0` 起项目自身代码采用 MIT License（`v0.3.1` 及更早历史版本仍沿用原有 MIT + Commons Clause 许可）。

### 工程、文档与发布改进

- 新增 Windows + macOS 统一日常检查工作流 `ci.yml`，为全部 GitHub Actions 补齐 `concurrency` 防重跑与完整 SHA 固定。
- 改为以根目录双语 `CHANGELOG.md` / `CHANGELOG.en.md` 为发布说明单一事实来源，`release.yml` 自动提取生成双语 Release Notes。
- 加固一键安装脚本（`install.sh` / `install.ps1`），拒绝符号链接/重解析点目标目录并显式报告回滚失败。
- 统一文档命名（`docs/user-guide.md`、`docs/architecture.md`）、相对链接、精确卸载命令与核心及历史文档双语支持。

## v0.3.1 (2026-12-03)

### 修复与改进

- 收紧便携版 `data/` 目录与配置校验，并在 Windows ACL 检查中兼容规范 SID 别名。
- 对齐 `v0.3.1` 发版流水线与跨平台安装升级说明，保留 macOS 安装指引。

## v0.3.0 (2026-12-02)

### 破坏性变更

- **统一两目录分离与 `config.json`**：安装版数据统一迁移至 `~/.wx-mini-video/`，便携版使用程序旁 `data/` 并严格锁定；不再使用旧 YAML 配置、外观缓存、旧下载目录布局和旧共享根证书。**升级步骤**：从 `v0.2.1` 或更早版本升级前请先备份旧配置与下载文件，安装新版后按提示信任新根证书，并在新生成的 `config.json` 中重新填写设置。

### 新增与改进

- 切换为紫色扁平化单主界面 UI、可读资源标题命名、三层有界日志与版本化平铺发布 ZIP。
- 支持 Scoop、Homebrew 与一键安装脚本分发，并启用 GitHub Actions 跨平台自动发版与构建溯源证明。

## v0.2.1 (2026-11-26)

- 完善自建 LGPLv3 FFmpeg 随包分发与 GPLv3 对应源码校验流程。
- 修复 Windows 终端复用与部分媒体下载稳定性问题。

## v0.2.0 (2026-10-25)

- 重构 TUI 为单主界面品牌化布局，统一目标选择区并移除冗余小程序名称步骤。
- 新增 HTTP-FLV 直播流识别与持续录制，以及按目标 AppID 与资源类型分级的下载目录布局。

## v0.1.3 (2026-08-11)

- 完善受管 FFmpeg 恢复指引与证书生命周期管理。

## v0.1.1 (2026-08-11)

- 从 JSON 媒体字段附近提取资源标题，方便在列表中辨认下载目标。
- 新增 `i` 快捷键查看资源详情（URL、来源、请求头摘要与缓存路径）。
- 直链下载支持从 `.part` 文件断点续传，结果写入 `downloads/history.jsonl`。

## v0.1.0 (2026-06-28)

- 首个面向 PC 微信小程序媒体嗅探与下载的独立版本。
