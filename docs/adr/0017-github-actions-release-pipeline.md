# 使用 GitHub Actions 自动构建、校验与发布 Release

[English](0017-github-actions-release-pipeline.en.md)

状态：已实施（2026-12-02）。补充并细化 [ADR 0010](0010-source-built-ffmpeg.md) 中关于正式分发随包自建 `ffmpeg` 与同页提供 GPLv3 对应源码的自动化发布约束。

当前 ZIP 契约、文档链接校验和 Release 说明生成方式见 [ADR 0018](0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.md)。下文记录原始决策。

## 背景

此前每次发布新版本都需要在本地手工执行版本修改、分别在 Windows 与 macOS 环境打包、手工生成 `SHA256SUMS.txt`、搬运三份自建 `ffmpeg` 的对应源码归档并上传 GitHub Release，既容易遗漏文档链接或 `AppVer` 一致性，也缺少多机原生校验与构建溯源证明。

借鉴 `seu-lecture-reserve-http` 的 tag 驱动自动化发布流水线，可将构建、校验、校验和与 Release 发布收敛至 `.github/workflows/release.yml`；同时须严格满足本仓库对自建 LGPLv3 `ffmpeg` 摘要强校验及 GPLv3 §6(d) 对应源码同页分发的合规要求。

## 决策

- **触发与公开形态**：通过推送 `v*` 标签自动触发（同时支持 `workflow_dispatch` 指定既有标签重跑），所有前置检查与双平台构建验收通过后**直接公开发布** Release，使流水线末尾可直接通过公网 HTTPS 运行 `build/ffmpeg/verify-release-sources.py` 完成闭环校验。
- **前置 `guard` 强校验与防覆盖保护**：
  - 在启动耗时构建前，`build/release/release_tool.py guard` 强制校验 `main.go` 的 `AppVer`、`CHANGELOG.md` 的 `## <tag>` 章节、`build/ffmpeg/ffmpeg-corresponding-sources.json` 的三架构 `source_url`，以及 `README.md`、`README.en.md`、`docs/macos-usage.md` 中的下载链接均与目标标签完全一致。
  - 若目标标签已存在公开（非草稿）GitHub Release，直接报错中止，严格禁止覆盖已发布版本；如遇发布缺陷一律递增补丁版本修复。
- **基线自建 `ffmpeg` 强校验复用**：通过 `build/ffmpeg/release-ffmpeg-baseline.json` 锁定稳定基线 Release（当前 `v0.3.0`）及 Windows / macOS 三架构自建 `ffmpeg` 二进制与 `LICENSE.txt` 的精确 SHA-256。Windows（`windows-2022`）与 macOS（`macos-15-intel`、`macos-15`）构建作业从基线压缩包提取并逐字节校验摘要后，显式通过 `WXMV_FFMPEG_DIR` 传入打包脚本，绝不回退第三方预编译包。
- **双平台原生构建与验收**：Windows 作业运行全量 Go/Echo/Python 测试并执行 `build\windows\build.bat windows`（含 `verify-package.ps1`）；macOS 作业同时在 Intel 与 Apple Silicon 上运行原生测试与完整原生 `build/macos/verify-macos.py`，仅由 `macos-15`（arm64）作业上传唯一一份通用 ZIP。
- **固定 6 附件发布、溯源与中文正文**：`publish` 作业汇总 2 份完整包、从基线拉取并强校验 `source_sha256` 的 3 份 `corresponding-source-*.tar.gz` 与统一的 `SHA256SUMS.txt`（不额外附带 `install.ps1`/`install.sh`）；使用 `actions/attest-build-provenance` 生成构建溯源证明；由脚本从 `CHANGELOG.md` 抽取当版分条简写正文并拼装中文下载与源码校验说明发布 Release，随后带重试运行 `build/ffmpeg/verify-release-sources.py`。
- **外部包管理器同步边界**：本流水线暂不引入跨仓库 PAT Secret 去自动更新 `muzijin701/scoop-bucket` 或 `muzijin701/homebrew-tap`；两处清单继续在 Release 公开后按 `SHA256SUMS.txt` 同步。

## 备选方案

- **只创建 Draft 草稿 Release 由人工点击公开**：虽多一层人工拦截，但未公开草稿附件无法被未认证 HTTPS 请求校验，`verify-release-sources.py` 会在发布前失效；改为把检查全部前移到 `guard` 与构建验收，通过后直接公开发布。
- **新建专用 `ffmpeg` 资产 Release 供 CI 拉取**：需额外维护一个不面向用户的占位 Release；直接锁定首个全量基线 `v0.3.0` 并在 JSON 中固定 SHA-256 即可满足不可变复用要求。
- **不再随新 Release 重复上传约 432 MB 对应源码，改为永久指向基线链接**：虽符合 GPLv3 同一服务器要求，但改变现有 `THIRD-PARTY-NOTICES.md`「同一 Release 同页获取」的表述且增加跨版本查找成本；由 CI 在 GitHub 内网搬运并校验可兼顾合规与用户单页获取体验。
- **macOS 发布仅跑单架构**：虽可节省数分钟 CI 时长，但可能遗漏另一架构的原生测试或包校验问题；发版频率低，保留双架构验证更稳妥。
- **在 `release.yml` 中引入跨仓库 PAT 自动更新 Scoop / Homebrew**：会增加仓库长期高权限凭据维护面；当前阶段暂不纳入，后续有需要再独立评估。

## 后果

- 后续发布版本只需在本地完成改动、递增版本号并同步 `CHANGELOG.md`、`README*`、`docs/macos-usage.md` 与 `ffmpeg-corresponding-sources.json`，提交推送后再打并推送 `vX.Y.Z` 标签即可完成全平台验证与发布。
- 未来升级 FFmpeg 或 OpenSSL 源码版本并经 `.github/workflows/ffmpeg.yml` 重新验收后，除更新 `sources.json` 与 `THIRD-PARTY-NOTICES.md` 外，须同步更新 `build/ffmpeg/release-ffmpeg-baseline.json` 与 `ffmpeg-corresponding-sources.json`。

> 路径更新：正文的 build/ 命令保留原决策背景；当前入口与布局见 [ADR 0019](0019-staged-build-outputs.md) 和 [开发与发布](../development.md)。
