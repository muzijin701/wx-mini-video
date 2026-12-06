# Keep Portable Distribution and Download Directory on macOS

[简体中文](0006-macos-portable-distribution.md)

Status: Requirement decision confirmed by user (2026-10-20), local adaptation implemented; real Mac acceptance, code signing, and notarization remain pending. **Installed Mode** data separation and portable `data/` conventions were amended by [ADR 0015](0015-two-dir-layout-config-json-and-bounded-logs.en.md) (2026-12-02).

The initial macOS release uses a portable universal ZIP supporting both Apple Silicon and Intel, retains the terminal TUI, and saves media by default to `downloads/` inside the fully extracted portable application directory. The user explicitly requested matching the Windows file layout, choosing portable distribution over the earlier DMG installer proposal and continuing both the layout from [ADR 0002](0002-portable-runtime-data.en.md) and the local private-key exception from [ADR 0005](0005-local-ca-lifecycle.en.md).

This choice requires handling macOS first-run protections (such as App Translocation) that affect double-click launching and sibling-directory resolution. The user accepts a one-time onboarding step on first launch or after moving the folder in order to keep everyday double-click launch and a portable directory experience; formal release still requires developer signing, Apple notarization, and dual-architecture real WeChat acceptance. Launch and directory-resolution behavior must be verified first—signing or notarization alone does not prove usability.

See [macOS Preview](../macos-usage.en.md) for testing instructions and verification boundaries.

The user later clarified that no Mac hardware is currently available and requested completing local adaptation first for subsequent user verification, replacing a "verify on real Mac before full adaptation" sequence without relaxing formal public-release gates (signing, notarization, and dual-architecture acceptance).

On 2026-10-20, the user requested publishing Windows and macOS bundles side by side in the latest `v0.1.8` Release. Release entrypoints are unified while recording platform acceptance status, exact build commits, and asset checksums separately; the unsigned, unnotarized, and unverified status on macOS remains explicitly documented.
