# Third-Party Components and License Notices

[简体中文](THIRD-PARTY-NOTICES.md)

This file documents the provenance, licenses, and corresponding-source access for third-party components shipped in `wx-mini-video` release archives. Project-authored code is licensed under the MIT License; third-party components retain their respective licenses.

## Bundled FFmpeg (Windows and macOS Complete Bundles)

The FFmpeg binaries shipped in release archives are built by this project from pinned official sources rather than third-party prebuilt binaries.

- Component: FFmpeg 9.0.2 (source-built, LGPLv3, statically linked with OpenSSL 3.5.9)
- Official FFmpeg source: <https://ffmpeg.org/releases/ffmpeg-9.0.2.tar.xz>
  - SHA-256: `8c3850283eb25fa026482078a04051e0be17347b09ef81a0849bec15a96e002e`
- Official OpenSSL source: <https://github.com/openssl/openssl/releases/download/openssl-3.5.9/openssl-3.5.9.tar.gz>
  - SHA-256: `603f5602e2eef00d77fbd429d34dcd5822bb301757a1bc9cdb24c670f1eb859a`
- Windows build toolchain: pinned w64devkit 2.10.1 plus pinned MSYS2, Perl, and Make; exact URLs, SHA-256 sums, and build parameters are recorded in `recipe/sources.json` and `records/` inside the corresponding-source archive.
- Configure flags: `--disable-autodetect --disable-gpl --disable-nonfree --enable-version3 --enable-openssl --disable-x86asm`, without external encoders such as x264/x265; m3u8 merging uses `-c copy`.
- Bundled binaries:
  - Windows: `ffmpeg/ffmpeg.exe`, SHA-256 `28ac632a227f7797197c44d0a3a2d43b8b97972594d5b77ec26d541cc1a17bdd`
  - macOS Intel: `ffmpeg/ffmpeg-amd64`, SHA-256 `a5be5105d84494c7e0a369a03dd5734ad940318d809f9b0a456b990daec3180a`
  - macOS Apple Silicon: `ffmpeg/ffmpeg-arm64`, SHA-256 `73190b699607d053d009492efeba7926a2280c7802549b08618599516488224e`
- Licenses: FFmpeg under LGPLv3 (with GPLv3/LGPLv3 license texts preserved), OpenSSL under Apache-2.0, plus MinGW runtime notices on Windows and IJG acknowledgment. Full texts are bundled in `ffmpeg/LICENSE.txt`. See <https://ffmpeg.org/legal.html>.

## Corresponding Source

As redistributor of the self-built FFmpeg binaries above, this project provides exact corresponding source archives alongside the binaries in the same GitHub Release under GPLv3 §6(d):

| Platform | Source archive | SHA-256 |
| --- | --- | --- |
| Windows amd64 | `corresponding-source-windows-amd64.tar.gz` | `c79b14b0464280bea45a6ed5a33b990f870942aaa65a44f269cc332dafbf6b9f` |
| macOS Intel | `corresponding-source-darwin-amd64.tar.gz` | `c42c6b99446554bedd4e1d7853004efec91c81787845c9b823a7a0da2f97eb90` |
| macOS Apple Silicon | `corresponding-source-darwin-arm64.tar.gz` | `554551cb0162cdbc17515f9605d08f33cec159f0f8f07e3b3f0b3331dfa5075e` |

Each archive includes the pinned upstream FFmpeg/OpenSSL source tarballs (plus Windows w64devkit toolchain sources), actual configure parameters, build and verification scripts, synthetic fixtures, build logs, verification records, `build-info.json`, and checksums. Source archives are hosted in the same Release via the same access path at no extra charge.

Historical Gyan/Martin third-party builds are no longer bundled; their notices remain in historical records only.

## On-Demand Managed FFmpeg (Fallback When Bundled FFmpeg Is Missing or Corrupted)

If bundled FFmpeg is missing, corrupted, or quarantined, the tool downloads a managed fallback directly from pinned upstream candidates rather than redistributing them in release archives:

- Windows: gyan.dev 9.0.2 essentials (primary), BtbN 2026-09-30 monthly 8.1 LGPL (fallback).
- macOS: Martin Riedl 9.0.2 amd64 / arm64 builds.

Download URLs, SHA-256 sums, and attribution remain in code and `scripts/windows/fetch-ffmpeg.ps1`; licenses are provided by upstream.

## GPLv3 Corresponding Source Note

FFmpeg is distributed under LGPLv3/GPLv3. This project distributes its own binary (MIT License) and self-built FFmpeg (LGPLv3) as an **aggregation**; FFmpeg is invoked as a separate process via CLI arguments. Recipients can obtain exact corresponding source for FFmpeg, OpenSSL, and build materials from the same GitHub Release and exercise their GPLv3 rights over the FFmpeg binary.

## Project License

`wx-mini-video` (Go module `github.com/muzijin701/wx-mini-video`) underwent an independent clean-room rebuild; starting with `v1.0.0`, project-authored code is licensed under the **MIT License** (see root `LICENSE`). Releases `v0.3.1` and earlier remain governed by their original MIT with Commons Clause notices.

## Aggregation Distribution

Each release archive aggregates two separate components: (1) `wx-mini-video` (MIT License) and (2) self-built FFmpeg (LGPLv3). They are not linked into a single combined work. Redistributors must keep this notice and `ffmpeg/LICENSE.txt` intact without removing or altering license or attribution information.
