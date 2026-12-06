# Store Runtime Data in the Portable Application Directory by Default

[简体中文](0002-portable-runtime-data.md)

Status: Superseded by [ADR 0015](0015-two-dir-layout-config-json-and-bounded-logs.en.md) (2026-12-02); historical decision record preserved below. Media subdirectories and file naming were previously amended by [ADR 0012](0012-per-appid-download-layout.en.md) (2026-10-25), and the CA private key exception is documented in [ADR 0005](0005-local-ca-lifecycle.en.md).

Distribution ZIP archives contain the executable, configuration template, documentation, and the **Complete Bundle**'s `ffmpeg/` directory (outside `.app` on macOS or beside the `.exe` on Windows). After extraction, an empty `download.dir` defaults to `downloads/` inside the portable application directory, holding media, caches, logs, certificates, and **Managed FFmpeg** (when falling back from missing or damaged **Bundled FFmpeg**). Choosing this directory over the current working directory or the user's public Downloads folder keeps the entire application portable and avoids writing runtime data outside the application tree. See [ADR 0007](0007-bundled-ffmpeg.en.md) for **Bundled FFmpeg**.

Switching the **Target AppID** or replacing the executable with a newer version preserves these runtime files; changing targets only clears current candidates and progress. **Direct Audio** shares the existing **Download Directory**, partial downloads, and history log.

When `WX_MINI_VIDEO_CONFIG` is explicitly set, an empty `download.dir` resolves to `downloads/` beside that configuration file; standard release archives keep the config beside the executable, preserving the portable layout by default.

2026-10-20 private key storage exception (see [ADR 0005](0005-local-ca-lifecycle.en.md)): the tool's generated root CA certificate and private key are stored in a local user directory rather than moving with the portable download directory; existing layouts for media and other data remain unchanged.
