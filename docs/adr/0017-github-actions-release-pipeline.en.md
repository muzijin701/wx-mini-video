# Automate Release Builds, Verification, and Publishing via GitHub Actions

[简体中文](0017-github-actions-release-pipeline.md)

Status: Implemented (2026-12-02). Supplements and specifies the automated release constraints in [ADR 0010](0010-source-built-ffmpeg.en.md) for shipping self-built **Bundled FFmpeg** and co-located GPLv3 corresponding source archives.

Current ZIP archive contracts, doc-link validation, and Release Notes generation are governed by [ADR 0018](0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.en.md). The original decision record is preserved below.

## Context

Previously, each release required manual local version bumps, separate Windows and macOS packaging, manual `SHA256SUMS.txt` generation, moving three self-built FFmpeg corresponding-source archives, and uploading to GitHub Releases—prone to missed doc links or `AppVer` drift, and lacking multi-host native verification and build provenance attestations.

Borrowing the tag-driven release pipeline pattern from `seu-lecture-reserve-http`, we converge builds, checks, checksums, and publishing into `.github/workflows/release.yml` while enforcing strict SHA-256 verification of self-built LGPLv3 FFmpeg and GPLv3 §6(d) same-page corresponding-source compliance.

## Decision

- **Trigger & public visibility**: Trigger automatically on pushing `v*` tags (with `workflow_dispatch` support for re-running an existing tag). Once pre-flight checks and dual-platform builds/verifications succeed, publish the GitHub Release directly as public so the final step can close the loop with `build/ffmpeg/verify-release-sources.py` over public HTTPS.
- **Pre-flight `guard` checks & overwrite protection**:
  - Before starting expensive builds, `build/release/release_tool.py guard` strictly verifies that `AppVer` in `main.go`, the `## <tag>` section in `CHANGELOG.md`, all three `source_url` entries in `build/ffmpeg/ffmpeg-corresponding-sources.json`, and download links in `README.md`, `README.en.md`, and `docs/macos-usage.md` match the target tag.
  - Abort immediately if a published (non-draft) GitHub Release already exists for the target tag; never overwrite a published release (fix release defects by bumping the patch version).
- **Strongly verified baseline FFmpeg reuse**: Pin the stable baseline Release (originally `v0.3.0`) and exact SHA-256 digests of Windows/macOS self-built FFmpeg binaries and `LICENSE.txt` in `build/ffmpeg/release-ffmpeg-baseline.json`. Windows (`windows-2022`) and macOS (`macos-15-intel`, `macos-15`) build jobs extract and byte-verify digests from the baseline archives and pass `WXMV_FFMPEG_DIR` explicitly, never falling back to third-party prebuilts.
- **Dual-platform native builds & verification**: The Windows job runs full Go/Echo/Python tests plus `build\windows\build.bat windows` (including `verify-package.ps1`); macOS jobs run native tests and full native `build/macos/verify-macos.py` on both Intel and Apple Silicon, with only `macos-15` (arm64) uploading the single universal ZIP.
- **Fixed 6-asset release, provenance, and release notes**: The `publish` job aggregates the 2 **Complete Bundles**, 3 `corresponding-source-*.tar.gz` archives fetched from baseline and verified against `source_sha256`, and unified `SHA256SUMS.txt` (excluding `install.ps1`/`install.sh`). It generates build provenance via `actions/attest-build-provenance`, extracts release notes from `CHANGELOG.md`, publishes the Release, and runs `build/ffmpeg/verify-release-sources.py` with retries.
- **External package manager sync boundary**: Do not introduce cross-repo PAT secrets into this pipeline to auto-update `muzijin701/scoop-bucket` or `muzijin701/homebrew-tap`; sync those manifests from `SHA256SUMS.txt` after the Release goes public.

## Alternatives Considered

- **Create a Draft Release for manual publishing**: Adds a human gate, but unauthenticated HTTPS requests cannot inspect draft assets, breaking `verify-release-sources.py` before publication. Moving all gates upfront into `guard` and build verification allows direct public release.
- **Maintain a dedicated FFmpeg-assets placeholder Release**: Adds an extra non-user-facing Release to manage; pinning baseline `v0.3.0` with SHA-256 digests in JSON satisfies immutable reuse directly.
- **Stop re-uploading ~432 MB of corresponding sources per release and link permanently to baseline**: Complies with GPLv3 same-server rules, but breaks `THIRD-PARTY-NOTICES.md`'s same-page availability guarantee and adds lookup friction; CI-internal transfer and verification preserve single-page access.
- **Run macOS release checks on one architecture only**: Saves a few CI minutes but risks missing architecture-specific test or verification regressions; dual-architecture checks are worthwhile at our release cadence.
- **Auto-update Scoop/Homebrew via cross-repo PAT in `release.yml`**: Widens long-lived high-privilege credential exposure; deferred for separate evaluation.

## Consequences

- Future releases only require local changes, version bump, syncing `CHANGELOG.md`, `README*`, `docs/macos-usage.md`, and `ffmpeg-corresponding-sources.json`, pushing commits, and pushing the `vX.Y.Z` tag.
- Future FFmpeg or OpenSSL source upgrades verified via `.github/workflows/ffmpeg.yml` must update `sources.json`, `THIRD-PARTY-NOTICES.md`, `build/ffmpeg/release-ffmpeg-baseline.json`, and `ffmpeg-corresponding-sources.json` together.

> Path update: `build/` commands above reflect the original decision context; see [ADR 0019](0019-staged-build-outputs.en.md) and [Development and Releases](../development.en.md) for current entrypoints and directory layout.
