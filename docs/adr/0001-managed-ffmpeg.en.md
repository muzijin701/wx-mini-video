# Use Managed FFmpeg by Default

[简体中文](0001-managed-ffmpeg.md)

Status: Amended by [ADR 0007](0007-bundled-ffmpeg.en.md) (2026-10-25). Default distribution switched to shipping **Bundled FFmpeg** in the **Complete Bundle**, demoting managed downloads to a fallback when bundled FFmpeg is missing or damaged. The original decision context is preserved below.

Release packages do not embed FFmpeg. An explicitly configured `download.ffmpeg` takes precedence; otherwise, on the user's first m3u8 media download, the tool uses **Managed FFmpeg** stored in the **Download Directory** and downloads it if absent, rather than silently picking up an arbitrary `ffmpeg` from the system `PATH`. Managed downloads pin both version and SHA-256 checksum; upgrades update the version and digest explicitly. This trades wait time on the first m3u8 download for an identifiable, reproducible runtime dependency.

Images, **Direct Video**, and **Direct Audio** are saved directly as original files without triggering FFmpeg preparation; audio m3u8 streams still follow the existing playlist pipeline and output `.mp4` without adding an audio transcoding path.
