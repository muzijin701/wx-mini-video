# 三个下载器的 HTTPS 捕获原理对比

[English](https-proxy-comparison.en.md)

按各仓库当前默认分支源码核对；发行包可能与源码分支不同。

| 项目 | HTTPS 捕获方式 | 证书来源与信任 | 资源处理方式 |
| --- | --- | --- | --- |
| `wx-mini-video` | 本地代理处理 HTTPS `CONNECT`，对经过代理的连接执行 MITM。 | 默认首次在本机生成并复用独立根证书/私钥，安装根证书到系统信任区；可配置外部证书。 | 旁路观察请求与响应，识别媒体资源。[根 CA 管理](../../internal/certificate/managed.go) · [CONNECT 处理](../../internal/localproxy/connect.go) · [媒体嗅探](../../internal/sniffer/miniprogram.go) |
| `putyy/res-downloader` | 本地系统代理；使用 `goproxy`，按域名规则选择 MITM 或普通隧道。 | Windows 将根证书加入 `LocalMachine\Root`。源码在 `core/app.go` 中内嵌证书和私钥，而非每台设备首次独立生成；这意味着该仓库中的 CA 密钥是共享的，安全属性不同于本项目的本机独立密钥。 | 在请求/响应代理回调中筛选资源，并由插件处理。源码：[core/proxy.go](https://github.com/putyy/res-downloader/blob/master/core/proxy.go)、[core/app.go](https://github.com/putyy/res-downloader/blob/master/core/app.go)、[Windows 证书安装](https://github.com/putyy/res-downloader/blob/master/core/system_windows.go)；[README 使用说明](https://github.com/putyy/res-downloader/blob/master/README.md)。 |
| `ltaoo/wx_channels_download` | 本地代理与系统代理处理 HTTPS；为代理流量提供证书，也可对 loopback 连接绕过 MITM。 | 优先使用有效配置证书或已经受信任的代理根证书；没有可复用的可信证书时生成本机 RSA 根 CA、保存证书和私钥并安装信任。源码还支持复用旧 SunnyNet 或 mitmproxy 证书。 | 面向微信视频号：拦截 `channels.weixin.qq.com` 的 HTML/JS，注入脚本并改写页面代码，以获取视频信息；另有视频解密处理。源码：[certificate_local.go](https://github.com/ltaoo/wx_channels_download/blob/main/internal/services/certificate_local.go)、[generate.go](https://github.com/ltaoo/wx_channels_download/blob/main/pkg/certificate/generate.go)、[interceptor.go](https://github.com/ltaoo/wx_channels_download/blob/main/internal/interceptor/interceptor.go)、[视频号页面拦截](https://github.com/ltaoo/wx_channels_download/blob/main/pkg/scraper/wxchannels/interceptor.go)；[README](https://github.com/ltaoo/wx_channels_download/blob/main/README.md)。 |

**结论：**三者都可通过“本地代理 + 受信任的根证书 + HTTPS MITM”读取代理连接中的 HTTPS 内容；但资源识别策略和根证书的生成、复用方式不完全相同。尤其 `res-downloader` 的源码把 CA 密钥对内嵌在程序中，而 `wx-mini-video` 默认按本机生成独立密钥；不要将三者的证书安全属性视为相同。
