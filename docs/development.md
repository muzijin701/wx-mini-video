# 开发与发布

[English](development.en.md)

用户上手见 [README](../README.md)，配置与架构见 [架构与维护指南](architecture.md)。本页是开发、构建与发布命令的入口。

## 本地检查

在仓库根目录运行。需要 Go 和 Python 3.12+；Windows 打包还需要 PowerShell，原生 macOS 检查依赖系统工具。

```text
go test -count=1 ./...
go vet ./...
python -B -m unittest discover -s scripts -p "test_*.py"
python -B -m unittest discover -s scripts/macos -p "test_*.py"
python -B -m unittest discover -s scripts/ffmpeg -p "test_*.py"
python -B -m unittest discover -s scripts/release -p "test_*.py"
git diff --check
```

## 构建完整包

Windows：

```powershell
$env:WXMV_FFMPEG_DIR = 'D:\path\to\windows-ffmpeg-bundle'
python -B scripts/build_package.py windows
```

macOS 通用测试版：

```sh
export WXMV_FFMPEG_DIR=/path/to/macos-ffmpeg-bundle
python3 -B scripts/build_package.py macos
```

`WXMV_FFMPEG_DIR` 指向已验证的自建 ffmpeg 目录和 `LICENSE.txt`；不设置时打包会用已固定摘要的第三方预编译 ffmpeg，仅供本地排障。参见 [FFmpeg 源码与构建](../scripts/ffmpeg/README.md)。

默认产物 `dist/` 只保留本次完整 ZIP（不含 `data/`）与 `SHA256SUMS.txt`，构建和验证失败不会改动上次产物；缓存和 FFmpeg 源码构建在 `.build/`。旧 `dist/` 若含解压包、数据、链接或任何非标准文件，工具会保留整个目录并拒绝覆盖。请改用 `--output-dir` 指定新目录，或先备份、迁走整个旧目录（若曾向该目录内写入数据，请在构建前先备份到 `dist/` 之外）。

Windows 在临时目录检查安装、升级、校验值、命令入口及 `--version`/`-v`/`--paths` 只读查询，不启动代理。macOS 原生构建还检查 `--data-dir` 隔离下的终端启动与退出；非 macOS 交叉构建只检查包内容。Finder、系统授权和真实微信仍需人工验收。已产出的 Mac ZIP 可以用 `python3 -B scripts/macos/verify-macos.py --package-only --archive <ZIP>` 检查（须保留匹配的 ffmpeg 目录或缓存）。

## 发布检查

1. 同步 `main.go` 的 `AppVer`、`CHANGELOG.md`、`CHANGELOG.en.md` 与 `scripts/ffmpeg/ffmpeg-corresponding-sources.json` 的对应源码入口。用 `python -B scripts/release/release_tool.py guard --root . --tag v2.0.0` 校验，版本号按本次发布调整。
2. 获得授权后才推送发布标签。`.github/workflows/release.yml` 在 Windows、Intel 和 Apple Silicon 上验收；全部通过后汇总 ZIP、对应源码和 SHA-256，再公开 Release。软件源只在公开附件复核通过后更新。
3. macOS 默认分发未签名测试版。另行做签名与公证时见 [macOS 使用说明](macos-usage.md#构建与正式签名)，产物与未签名包分隔。

参见 [单一数据目录与 CLI/配置 v2 决策](adr/0021-single-user-data-dir-cli-and-config-v2.md)、[发布包布局与自动发版决策](adr/0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.md) 和 [构建产物决策](adr/0019-staged-build-outputs.md)。本地构建不会推送或创建 Release。
