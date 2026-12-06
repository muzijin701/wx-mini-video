# ADR 0020: 自研本地代理与洁净室重建后的 MIT 许可

[English](0020-native-local-proxy-and-clean-room-mit.en.md)

状态：已采纳（2026-12-06）

## 背景

本地代理原先依赖 Echo 及其本地补丁。独立洁净室重建将代理生命周期与媒体嗅探分开，收敛依赖，并明确新旧发行版的许可边界。

## 决策

- 移除 `third_party/echo/`、`github.com/ltaoo/echo` 及二十余个不再使用的传递依赖，撤除 `internal/interceptor/`。由纯 Go 标准库实现的 [本地代理](../../internal/localproxy/) 负责转发与旁路观察，其 [controller](../../internal/localproxy/controller/) 管理启停和系统代理，[媒体嗅探](../../internal/sniffer/) 消费观察结果。
- 固定本地代理的三项运行边界：
  1. 媒体和 HTTP-FLV 直播流零正文缓冲、直接流式转发。嗅探器可按需选取文本、JSON、HTML 和 m3u8 响应体，在转发时旁路采集，每个响应最多 4 MiB。
  2. 在内存中按需签发叶证书，优先使用 TLS SNI，缺失时回退到 `CONNECT` 主机名。幂等的 `Close()` 关闭监听器与连接，并清空叶证书缓存。
  3. 透明转发 WebSocket `Upgrade` 握手，升级后双向透传。
- 洁净室重写剩余源自上游的 `internal/certificate/` 三个文件和 `internal/system/` 七个文件，并审计 `main.go` 与 `internal/config/config.go`。
- 将 Go 模块路径统一为小写 `github.com/muzijin701/wx-mini-video`，移除为 Go 1.20 兼容而设置的旧 `exclude` 和 `replace` 块。
- 保留现有 GitHub 仓库和完整提交历史，禁止强制推送。项目代码自 `v1.0.0` 起采用 [MIT License](../../LICENSE)，`v0.3.1` 及更早的历史发行版仍适用原有的 MIT + Commons Clause 许可。

## 备选方案

- 继续维护 Echo 补丁会延续对上游代理行为和传递依赖的维护成本。
- 新建仓库或重写历史会割裂现有提交、问题与发布记录。

## 后果

- 项目直接维护证书签发、流式转发、连接回收和升级透传，归属规则继续遵循 [ADR 0008](0008-target-attribution.md)。
- 切出 `v1.0.0` 时同步更新 `AppVer` 与 FFmpeg 对应源码清单。随包组件继续适用各自许可。见 [第三方组件与许可声明](../../THIRD-PARTY-NOTICES.md)。
