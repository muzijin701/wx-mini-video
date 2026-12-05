# macOS 测试版

[English](macos-usage.en.md) · [快速上手](../README.md)

适用 macOS 13 及以上，Apple Silicon 与 Intel 共用一个未签名 ZIP。 [下载最新版](https://github.com/muzijin701/wx-mini-video/releases/latest)。下载、升级和基本操作见 [快速上手](https://github.com/muzijin701/wx-mini-video/blob/main/README.md)；筛选、直播录制及快捷键见 [进阶操作](https://github.com/muzijin701/wx-mini-video/blob/main/docs/usage.md)。

## 开始使用

1. 使用便携包时，完整解压；`.app`、`data/` 和 `ffmpeg/` 在同一层，不要单独移动 `.app`，也不要把下载放进它。
2. 打开 `wx-mini-video.app`。如果 macOS 拦截，在「隐私与安全性」中针对该应用允许。若系统出现首次运行保护隔离提示，按引导将应用拖出再拖回解压目录后重试。
3. 按提示允许控制 Terminal，并允许信任本机根证书。应用在当前用户钥匙串中设置证书；启用或恢复系统代理会请求管理员授权，TUI 本身以普通用户运行。

## 网络与证书排障

- 已有 HTTP/HTTPS 代理、PAC、SOCKS、认证代理或活动 VPN 默认路由冲突时会提示处理；程序不会覆盖需认证的配置。
- 运行中活动接口变化时停止发现并恢复原代理，按 `Ctrl+R` 重启。同一接口内的 Wi-Fi 热点切换不保证被识别。
- 信任未建立时，可在钥匙串访问中导入 `<数据目录>/WxMiniVideoRoot.cer` 并核对指纹；不要导入或分享含私钥的 `certificates/root-ca.pem`。正常退出保留证书，停用时按实际指纹删除；旧共享证书指纹为 `D70CD039051F77C30673B8209FC15EFA650ED52C`。
- 异常终止后重新运行，等界面显示「代理运行中」后按 `Ctrl+Q` 退出。仍无法恢复时，在系统设置中只移除指向本工具的代理地址。

## 验证反馈

[macOS 原生 CI](https://github.com/muzijin701/wx-mini-video/actions/workflows/macos.yml) 在 Intel 和 Apple Silicon 上检查通用包、ffmpeg、分段媒体和隔离终端启动；不替代 Finder 双击、系统授权、终端鼠标/缩放和真实微信验收。

反馈故障时请附上处理器、macOS/微信版本、复现步骤和错误摘要。不要发送私钥、Cookie、鉴权头或带签名的完整 URL。

## 构建与正式签名

通用包构建、包内容校验与源码验证见 [开发与发布](https://github.com/muzijin701/wx-mini-video/blob/main/docs/development.md#构建完整包)。ZIP 包内包含应用图标、空 `data/`、双架构 ffmpeg 及许可，不应包含下载内容或私钥。

有签名材料的维护者可在 Mac 上执行：

```sh
export MACOS_SIGN_IDENTITY='Developer ID Application: YOUR NAME (TEAMID)'
export MACOS_NOTARY_PROFILE='your-existing-keychain-profile'
bash scripts/macos/sign-macos.sh
```

签名完成后，程序包和校验清单位于 `dist-signed/`，不会改写未签名包。签名与公证只覆盖 `.app`，不覆盖包外 ffmpeg；Gatekeeper 行为仍需真机验证。发布须有明确授权。
