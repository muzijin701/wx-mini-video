# Build FFmpeg from Pinned Official Sources and Archive Complete Build Materials

[简体中文](0010-source-built-ffmpeg.md)

Status: Implemented (2026-10-25). Local Windows amd64 builds and GitHub Actions macOS Intel and Apple Silicon builds passed all 12 real merge checks, and corresponding source archives shipped with the `v0.1.9` Release. Amends the third-party binary choice in [ADR 0007](0007-bundled-ffmpeg.en.md) while keeping the **Complete Bundle** and **Managed FFmpeg** fallback experience unchanged. Subsequent GitHub Actions release rules for strongly verified baseline FFmpeg and corresponding source reuse are recorded in [ADR 0017](0017-github-actions-release-pipeline.en.md).

## Context

The Gyan and Martin prebuilt binaries used before `v0.1.9` lacked complete corresponding sources, external library versions, and build materials, leaving the old source index unverified. Attaching only an FFmpeg Git commit or switching to an LGPL-labeled prebuilt binary cannot prove that published materials correspond to the distributed binary.

Because the project invokes FFmpeg with `-c copy` without re-encoding video, it does not need external x264/x265 encoders to save H.264/HEVC media. The [FFmpeg Streamcopy documentation](https://ffmpeg.org/ffmpeg.html#Streamcopy) confirms that streamcopy performs no decoding or re-encoding.

## Decision

- Pin official FFmpeg 9.0.2 and OpenSSL 3.5.9 source tarballs by URL and SHA-256 digest; verify FFmpeg's signature per [FFmpeg release verification](https://ffmpeg.org/download.html#release-verification).
- Avoid aggressive stripping of internal formats. Keep HLS, TS/fMP4, H.264/HEVC, AAC, AES-128, HTTP(S), auth headers, and redirects; drop unrelated external libraries and link only OpenSSL for TLS.
- Use pinned OpenSSL across all three platforms to avoid macOS Secure Transport's lack of TLS 1.3 (see [Apple Secure Transport documentation](https://developer.apple.com/documentation/security/secure-transport)). Build FFmpeg under LGPLv3 and keep OpenSSL under Apache-2.0; invoke FFmpeg only as an external subprocess without linking.
- Build Windows amd64 with pinned portable w64devkit, and macOS Intel and Apple Silicon natively. Archive sources, configure flags, licenses, toolchain metadata, verification records, and binary digests together. On Windows, archive full pinned toolchain sources to cover static runtime materials; pinned MSYS2, Perl, and Make are isolated build tools that never modify the host system.
- License the FFmpeg build scripts independently under plain MIT (without Commons Clause) as part of the corresponding source materials, without changing the main application's license.
- Update app packaging and **Managed FFmpeg** pinned sources only after native builds and all 12 real merge checks pass; retain release verification gates so adding scripts alone cannot flip any architecture's `reviewed` flag to `true`.
- Starting in `v0.1.9`, publish verified builds and corresponding source archives directly on the Release page rather than relying on expiring GitHub Actions artifacts as the sole source entrypoint.

See [Building FFmpeg from Pinned Sources](../../scripts/ffmpeg/README.en.md) for build commands, layout, and verification entrypoints.

Packaging constraint: official releases must set `WXMV_FFMPEG_DIR` to verified self-built binaries and matching `LICENSE.txt`. When unset, packaging falls back to third-party prebuilts for local debugging; source-index checks alone do not replace or prove packaged binaries, so release verification must confirm actual archive digests match build records.

## Trade-offs

We take on FFmpeg/OpenSSL security updates and three-architecture build maintenance in exchange for direct traceability between inputs, configure flags, and outputs. Sources and binaries must be archived permanently per version rather than referencing rolling `latest` URLs; each FFmpeg upgrade requires re-verification, while Go-only changes do not require rebuilding FFmpeg.

Without local Mac hardware, native macOS compilation and checks run in GitHub Actions; macOS 13 minimum-version support, signing, notarization, and real WeChat acceptance remain required gates.
