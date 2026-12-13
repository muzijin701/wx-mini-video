# macOS Preview

[简体中文](macos-usage.md) · [Quick start](../README.en.md)

Supports macOS 13+ with a single unsigned universal ZIP for Apple Silicon and Intel. [Download latest](https://github.com/muzijin701/wx-mini-video/releases/latest). For installation, upgrades, and basic steps, see [Quick start](../README.en.md); for filtering, live recording, and shortcuts, see [More usage tips](user-guide.en.md).

## Getting started

1. When running from an unpacked archive, extract everything together; keep `.app` and `ffmpeg/` in the same folder. Do not move `.app` alone or save downloads inside it. All launch methods share `~/.wx-mini-video/` by default (overridable with `--data-dir <path>`).
2. Open `wx-mini-video.app`. If macOS blocks it, allow it under **Privacy & Security**. If Gatekeeper App Translocation triggers on first launch, drag the app out of the extracted folder and back in, then try again.
3. Allow Terminal control and root certificate trust when prompted. The certificate is added to your user keychain; enabling or restoring the system proxy prompts for administrator permission while the TUI runs as your normal user.

## Network and certificate troubleshooting

- Conflicts with an existing HTTP/HTTPS proxy, PAC, SOCKS, authenticated proxy, or active VPN default route are reported; the app will not overwrite authenticated proxy settings.
- If the active network interface changes while running, discovery stops and the original proxy is restored; press `Ctrl+R` to restart. Switching Wi-Fi hotspots on the same interface may not be detected.
- If trust is not established, import `<data>/WxMiniVideoRoot.cer` in Keychain Access and verify its fingerprint. Never import or share `certificates/root-ca.pem` (contains the private key). Normal exit keeps the certificate; when uninstalling, delete it by fingerprint (legacy shared certificate fingerprint: `D70CD039051F77C30673B8209FC15EFA650ED52C`).
- After an unexpected crash, relaunch the app, wait for “代理运行中” (proxy running), and press `Ctrl+Q` to quit cleanly. If needed, remove only this tool's proxy address in System Settings.

## Feedback

[Native CI](https://github.com/muzijin701/wx-mini-video/actions/workflows/ci.yml) verifies the universal bundle, ffmpeg, segmented media, and isolated terminal launch on Intel and Apple Silicon. It does not replace Finder double-click, OS authorization, terminal mouse/resizing, or real WeChat testing.

When reporting issues, include your CPU architecture, macOS/WeChat versions, reproduction steps, and error summary. Never send private keys, cookies, auth headers, or signed URLs.

## Building and signing

See [development and release](development.en.md#building-complete-bundles) for universal bundle builds and verification. The ZIP ships the app icon, dual-arch FFmpeg, and licenses, with no `data/` directory, downloads, or private keys. Maintainers with signing credentials can run:

```sh
export MACOS_SIGN_IDENTITY='Developer ID Application: YOUR NAME (TEAMID)'
export MACOS_NOTARY_PROFILE='your-existing-keychain-profile'
bash scripts/macos/sign-macos.sh
```

Signed bundles and checksums are written to `dist-signed/` without modifying the unsigned archive. Signing and notarization cover `.app` only, not the external `ffmpeg` binaries.
