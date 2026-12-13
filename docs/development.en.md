# Development and Releases

[简体中文](development.md)

For user onboarding, see [README](../README.en.md); for architecture and configuration details, see [Architecture & Maintenance Guide](architecture.en.md). This page is the entrypoint for development, build, and release commands.

## Local checks

Run from the repository root. Requires Go and Python 3.12+; Windows packaging also needs PowerShell, and native macOS checks require macOS system tools.

```text
go test -count=1 ./...
go vet ./...
python -B -m unittest discover -s scripts -p "test_*.py"
python -B -m unittest discover -s scripts/macos -p "test_*.py"
python -B -m unittest discover -s scripts/ffmpeg -p "test_*.py"
python -B -m unittest discover -s scripts/release -p "test_*.py"
git diff --check
```

## Building complete bundles

Windows:

```powershell
$env:WXMV_FFMPEG_DIR = 'D:\path\to\windows-ffmpeg-bundle'
python -B scripts/build_package.py windows
```

macOS universal preview:

```sh
export WXMV_FFMPEG_DIR=/path/to/macos-ffmpeg-bundle
python3 -B scripts/build_package.py macos
```

`WXMV_FFMPEG_DIR` points to the verified self-built FFmpeg directory and `LICENSE.txt`; when unset, packaging falls back to pinned prebuilt FFmpeg for local debugging only. See [FFmpeg Source Builds](../scripts/ffmpeg/README.en.md).

By default `dist/` retains only the latest complete ZIP (with no `data/` directory) and `SHA256SUMS.txt`. Build or verification failures leave the previous output untouched; caches and FFmpeg source builds live in `.build/`. If an existing `dist/` contains extracted bundles, user data, symlinks, or unexpected files, the tool preserves it and refuses to overwrite. Use `--output-dir` or back up and move any data outside `dist/` first.

Windows verifies install, upgrade, checksums, CLI entrypoints, and `--version`/`-v`/`--paths` read-only queries in temp directories without starting the proxy. Native macOS builds also verify isolated `--data-dir` terminal launch and exit; non-macOS cross-builds check archive layout only. Finder, OS prompts, and real WeChat still require manual acceptance. Existing macOS ZIPs can be re-checked with `python3 -B scripts/macos/verify-macos.py --package-only --archive <ZIP>`.

## Release checklist

1. Sync `AppVer` in `main.go`, `CHANGELOG.md`, `CHANGELOG.en.md`, and `scripts/ffmpeg/ffmpeg-corresponding-sources.json`. Validate with `python -B scripts/release/release_tool.py guard --root . --tag v2.0.0` (adjust tag for the release).
2. Push the release tag only after explicit authorization. `.github/workflows/release.yml` validates Windows, Intel macOS, and Apple Silicon macOS, gathers ZIPs, corresponding sources, and SHA-256 sums, extracts bilingual release notes from `CHANGELOG.md` and `CHANGELOG.en.md`, and publishes the GitHub Release. Update Scoop and Homebrew only after verifying public Release assets.
3. macOS ships unsigned previews by default. For signing and notarization, see [macOS Preview](macos-usage.en.md#building-and-signing); signed artifacts stay separate from unsigned bundles.

See [ADR 0021](adr/0021-single-user-data-dir-cli-and-config-v2.en.md), [ADR 0018](adr/0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.en.md), and [ADR 0019](adr/0019-staged-build-outputs.en.md). Local builds never push or create Releases.
