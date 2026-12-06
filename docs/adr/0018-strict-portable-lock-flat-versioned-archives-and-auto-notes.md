# 锁定便携模式、版本化平铺 ZIP 与自动发布说明

[English](0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.en.md)

状态：已实施（2026-12-03）；发布说明条款已修订（2026-12-06）：现以根目录双语 [CHANGELOG.md](../../CHANGELOG.md)（及对应英文版 `CHANGELOG.en.md`）为单一事实来源，由 `release.yml` 自动提取先中后英 Release Notes，不再使用 `--generate-notes`。其余便携模式锁定与版本化平铺 ZIP 决策继续生效。修订 [ADR 0015](0015-two-dir-layout-config-json-and-bounded-logs.md) 的数据选址，以及 [ADR 0017](0017-github-actions-release-pipeline.md) 的打包和发布说明。

## 背景

便携目录不可写时自动切换到用户主目录，会在另一处生成配置、证书和下载记录。Windows 目录联接可能带有重解析点属性，应用也需要检查这一属性。发布包的文件名曾缺少版本号，macOS 包还多一层目录。手工维护发布正文与逐版本下载链接增加了发版步骤。

## 决策

- 使用 `os.Lstat` 检查程序旁的 `data`。路径存在时锁定便携模式，要求它是可写的普通目录。拒绝符号链接与 Windows `FILE_ATTRIBUTE_REPARSE_POINT`，目录检查失败时终止启动。仅当 `data` 不存在时检查 `~/.wx-mini-video`。若该路径已存在，检查它是否为可写的普通目录。若需要创建，则检查用户主目录是否为可写的普通目录，并拒绝符号链接和重解析点。
- 从 `main.go` 的 `AppVer` 取版本号并去掉前导 `v`。发布包命名为 `wx-mini-video-<版本>-windows-x86_64.zip` 和 `wx-mini-video-<版本>-macos-universal-unsigned.zip`。程序、空 `data/`、`ffmpeg/`、`README.md` 和 `THIRD-PARTY-NOTICES.md` 直接放在 ZIP 根目录。安装脚本移除随包 `data/`，进入安装模式。基线清单继续使用 v0.3.0 的历史附件名称及包内路径，供 `fetch-ffmpeg` 精确校验并提取二进制。
- 发布前检查标签与 `AppVer`、GPLv3 对应源码清单及文档链接的一致性，并禁止覆盖已公开的 Release。用户文档链接到最新 Release。发布流程保留两个 ZIP、三份对应源码、统一 `SHA256SUMS.txt` 和构建溯源证明，使用 `gh release create --generate-notes --verify-tag` 公开发布。公开后继续校验对应源码附件。

## 后果

- 便携用户启动失败时，可根据错误中的路径修复 `data/` 的目录类型或写权限。两种模式使用各自选定的数据位置。
- 手工解压时使用单独的目录，以便一起移动程序和随包文件。包管理器更新时需采用新附件名与 SHA-256，并在安装过程中移除空 `data/`。
- 发版时同步 `AppVer` 与对应源码清单的版本链接即可。版本历史与更新说明集中在 GitHub Releases。
