# ADR 0019: Separate Build Staging and Build Output Directories

[简体中文](0019-staged-build-outputs.md)

Status: Adopted. Supplements [ADR 0018](0018-strict-portable-lock-flat-versioned-archives-and-auto-notes.en.md).

## Context

Legacy builds wrote temporary binaries, caches, extracted trees, and ZIPs directly into `dist/`. Build failures could leave partial outputs behind, and running a portable build inside an extracted tree could create real user data—so `dist/` could neither safely accumulate stale files nor be wiped blindly by default.

## Decision

Separate the **Build Staging Directory** from the **Build Output Directory**. Each platform builds and verifies its **Complete Bundle**, install/upgrade behavior, and checksum manifest in staging before atomically swapping the previous output via sibling directory rename. Previous verified outputs remain usable throughout a build; failed swaps attempt rollback and preserve a backup if rollback fails. Existing directories containing unexpected files, extracted bundles, or any `data/` directory are never auto-cleaned—users must explicitly move them away or pick another `--output-dir`.

The trade-off is requiring enough disk space for both old and new bundles during a build, plus one-time manual cleanup of legacy output directories. Because the Windows Go linker requires a real icon resource object in the source directory, that controlled object is placed temporarily during compilation and removed afterward without overwriting existing objects. Source-build caches and raw FFmpeg verification materials never enter the **Build Output Directory**.

See [Development and Releases](../development.en.md) for commands and platform constraints.
