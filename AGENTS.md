# AGENTS.md

## 项目

`wx-mini-video`（Go 模块 `github.com/MuZiJin701/wx-mini-video`）是 Windows 优先、同时提供 macOS 未签名测试版的单二进制 Go TUI：通过本地 HTTPS 代理识别 PC 微信目标小程序加载的图片、直链视频、直链音频、m3u8 和 HTTP-FLV 直播流，并下载到本地。

## 先读

- **术语：** `GLOSSARY.md`。
- **架构、配置、构建与排障：** [维护指南](docs/guide.md)。
- **用户流程：** `README.md` / `README.en.md`；macOS 见 `docs/macos-usage.md`。**版本历史：** [GitHub Releases](https://github.com/MuZiJin701/wx-mini-video/releases)。
- **数据选址、ZIP 布局与发布说明：** [ADR 0018](docs/adr/0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.md) 修订 ADR 0015 与 ADR 0017。
- **ffmpeg 许可与源码义务：** `THIRD-PARTY-NOTICES.md`、`build/ffmpeg/README.md`、[ADR 0007](docs/adr/0007-bundled-ffmpeg.md)、[ADR 0010](docs/adr/0010-source-built-ffmpeg.md)。
- **关键决策：** [ADR 0008](docs/adr/0008-target-attribution.md) 归属语义、[ADR 0009](docs/adr/0009-user-scoped-windows-runtime.md) 与 [ADR 0016](docs/adr/0016-windows-terminal-reuse.md) Windows 启动/终端复用、[ADR 0011](docs/adr/0011-single-main-surface-ui.md) UI、[ADR 0012](docs/adr/0012-per-appid-download-layout.md) 下载目录、[ADR 0013](docs/adr/0013-live-stream-recording.md) 直播录制、[ADR 0014](docs/adr/0014-purple-flat-ui-and-readable-names.md) 紫色扁平化 UI 与可读名称、[ADR 0015](docs/adr/0015-two-dir-layout-config-json-and-bounded-logs.md) 两目录分离/单一 `config.json`/三层有界日志、[ADR 0017](docs/adr/0017-github-actions-release-pipeline.md) GitHub Actions 自动发版。
- **代码入口：** `main.go`、`internal/app/`（运行时）、`internal/config/`（两级选址与 `config.json`）、`internal/logging/`（有界轮转日志）、`internal/tui/`（TUI）、`internal/interceptor/`（嗅探）、`internal/miniprogram/`（目标与候选）、`internal/minidownload/`（下载）、`internal/certificate/`（证书）、`internal/system/`（终端/代理/进程）、`third_party/echo/`（代理库 patch）。

## Agent skills

- Issue tracker：GitHub Issues `MuZiJin701/wx-mini-video`，用 `gh`；见 `docs/agents/issue-tracker.md`。
- Triage labels：`needs-triage`、`needs-info`、`ready-for-agent`、`ready-for-human`、`wontfix`，加 `bug`/`enhancement`；见 `docs/agents/triage-labels.md`。
- Domain docs：单上下文，`GLOSSARY.md` + `docs/adr/`；见 `docs/agents/domain.md`。

## 变更

- 先检查相关实现、调用方、测试和已有未提交修改；保留无关用户修改。
- 用现有模式完成最小正确改动；在共享路径修复根因。
- 用户可见行为、配置、构建或发布变化时同步更新对应文档；维护决策写入 `docs/adr/`。
- 项目文档使用中文；代码标识、命令和专有名词保留原文。
- `docs/images/{poster.png,screenshot.png}` 为唯一入库图像展示资产；`dist/`、`downloads/`、本地临时截图、日志、临时 `.syso`/exe、ffmpeg 二进制与许可缓存只留本地；`build/licenses/` 下的 GPL 全文与根目录 `THIRD-PARTY-NOTICES.md` 必须提交。
- 不放宽目标候选的严格匹配，归属与标记语义以 [ADR 0008](docs/adr/0008-target-attribution.md) 为准。

## 验证与提交

- Go 修改后运行 `go test -count=1 ./...`、`go vet ./...`；修改 `third_party/echo/` 后加跑 `go test -count=1 github.com/ltaoo/echo/...`。
- Windows 分发改动后运行 `cmd /c build\windows\build.bat windows`；包内只可有 `README.md`、`wx-mini-video.exe`、`data/`（空目录）、`ffmpeg\ffmpeg.exe`、`ffmpeg\LICENSE.txt`、`THIRD-PARTY-NOTICES.md`。
- macOS 分发改动后运行 `go run ./build/macos` 和 `python3 build/macos/verify-macos.py`。
- 修改 `build/` 后运行 `python -B -m unittest discover -s build/macos -p "test_*.py"`、`python -B -m unittest discover -s build/ffmpeg -p "test_*.py"` 与 `python -B -m unittest discover -s build/release -p "test_*.py"`；三架构 ffmpeg 自建按 `build/ffmpeg/README.md`。
- 文档改动至少运行 `git diff --check`。
- 每次完成修改后提交 Git；除非用户明确要求，不推送远程仓库。
