# Building FFmpeg from Pinned Sources

[简体中文](README.md)

The build scripts, verification scripts, and synthetic fixtures in this directory are independently licensed under [MIT](LICENSE). Bundled FFmpeg builds are licensed under LGPLv3 and OpenSSL under Apache-2.0.

This directory is the build and verification entrypoint replacing third-party prebuilt FFmpeg binaries. Windows amd64 local builds and macOS amd64/arm64 GitHub Actions builds pass all 12 real merge checks, with corresponding source archives distributed alongside releases. See [ADR 0010](../../docs/adr/0010-source-built-ffmpeg.en.md).

## Pinned inputs

All URLs and SHA-256 hashes are pinned in `sources.json`:

- Official FFmpeg 9.0.2 source tarball, verified against official signing key `FCF986EA15E6E293A5644F10B4322F04D67658D8`.
- Official OpenSSL 3.5.9 tarball with SHA-256 matching OpenSSL's official release digest.
- Windows uses portable w64devkit 2.10.1 (binary and full toolchain sources pinned) plus pinned MSYS2 20260927, MSYS Perl 5.42.3-1, and MSYS Make 4.4.1-2 extracted only under `.build/` without modifying system `PATH`.
- macOS uses native Xcode Command Line Tools and system `sh`/`perl`/`make` targeting macOS 13.0+ separately on Intel and Apple Silicon.

Requires Python 3.12+. The build keeps FFmpeg's default internal codecs, muxers, and protocols while disabling auto-detection, GPL/nonfree, device capture, docs, and extra CLI binaries. Static OpenSSL is the only enabled external library under LGPLv3 (no x264/x265), with assembly disabled to minimize toolchain dependencies.

## Local and CI commands

Run the command matching your host from the repository root:

```text
python -B scripts/ffmpeg/build.py windows-amd64
python3 -B scripts/ffmpeg/build.py darwin-amd64
python3 -B scripts/ffmpeg/build.py darwin-arm64
```

Use `--jobs 4` to control parallelism. Failed builds retain isolated workspaces and logs without touching user download folders or existing app bundles.

`.github/workflows/ffmpeg.yml` is manually triggered (`workflow_dispatch`) on native Windows, Intel macOS, and Apple Silicon runners. It uploads build and source artifacts only—never creates Releases, switches defaults, or touches system certificates/proxies.

Outputs are written under `.build/ffmpeg-selfbuilt/<platform>/`:

- `ffmpeg.zip`: standalone binary and combined LGPLv3/GPLv3, OpenSSL Apache-2.0, and IJG notices.
- `corresponding-source.tar.gz`: pinned FFmpeg/OpenSSL sources, Windows toolchain sources, build/test scripts, configure flags, and build/verification logs.
- `build-info.json`: input hashes, actual configure flags, output hashes, and verification records.

On Windows, OpenSSL's static archive rule applies a build-only patch (`records/openssl-windows-ar.patch`) batching 100 object files per `ar` invocation instead of 500 to stay under Windows command-line limits, without altering cryptography code.

Because GitHub Actions artifacts expire after 30 days, every verified upgrade must archive binaries, corresponding sources, and records to a permanent release location and update `scripts/ffmpeg/ffmpeg-corresponding-sources.json`.

## Integrating into complete app bundles

Extract the verified `ffmpeg.zip` inputs (`ffmpeg.exe` + `LICENSE.txt` on Windows; `ffmpeg-amd64`, `ffmpeg-arm64`, and combined `LICENSE.txt` on macOS), verify digests against `build-info.json`, set `WXMV_FFMPEG_DIR`, and run `scripts/build_package.py` per [Development and Releases](../../docs/development.en.md#building-complete-bundles).

Before releasing, run `python3 scripts/ffmpeg/verify-release-sources.py` and verify the bundled binary, license, and notices in the actual app ZIP.

## Verification

```text
python -B -m unittest discover -s scripts/ffmpeg -p "test_*.py"
```

Builds automatically run `verify.py`, and CI also runs `verify_artifacts.py`:

```text
python -B scripts/ffmpeg/verify_artifacts.py .build/ffmpeg-selfbuilt/windows-amd64
```

`verify.py` validates version, license, flags, protocols (`file`/`http`/`https`/`tcp`/`tls`/`crypto`/`data`), and 12 real merges across H.264+AAC TS, HEVC+AAC fMP4, and AES-128 encrypted H.264 HLS over local playlist, HTTP, TLS 1.2-only, and TLS 1.3-only servers (including cookies/auth headers, redirects, query preservation, and full stream decoding). Temporary test certificates are never installed to the system trust store, and synthetic 64×64 / 440 Hz fixtures contain no user data. This does not replace real WeChat downloads or real macOS 13 signing/notarization acceptance.
