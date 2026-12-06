# wx-mini-video Glossary

[简体中文](GLOSSARY.md)

`wx-mini-video` saves media from desktop WeChat Mini Programs, with Windows stable releases and an unsigned macOS preview. This file defines the project's domain vocabulary only.

## Language

**Target AppID**:
The Mini Program identifier chosen by the user to scope media sniffing.
_Avoid_: session tag, target name

**Request Source AppID**:
The Mini Program source identifier extracted from network requests, distinct from the user-selected Target AppID.
_Avoid_: session tag, real AppID

**Mini Program Discovery**:
Identifying Mini Program AppIDs from observed network traffic so the user can pick a target.
_Avoid_: media sniffing, installed Mini Program list

**Target Selector**:
The UI area combining manual AppID input and the **Discovered List** for confirming a target.
_Avoid_: input mode, discovery mode

**Target Bar**:
The single-line summary shown after target confirmation when the **Target Selector** collapses, displaying the active **Target AppID** (with optional **Business Domain Hint**) and a Change Target action.
_Avoid_: target title bar, status bar

**Discovered List**:
The continuously updated list of Mini Program AppIDs (with optional **Business Domain Hints**) and first/last-seen timestamps inside the **Target Selector**.
_Avoid_: installed list, target list

**Business Domain Hint**:
Common business domains inferred from a Mini Program's traffic to help recognize an AppID in the **Discovered List** and **Target Bar**; never used for attribution or **Target Directory** naming.
_Avoid_: Mini Program name, target name, alias

**Action Button Bar**:
The flat single-row bar of clickable shortcut-labeled action buttons above the media table (wraps when narrow).
_Avoid_: toolbar, menu bar

**Appearance Dropdown**:
The control on the right of the **Brand Area** offering System / Light / Dark modes (also reachable via Tab from the Target Selector).
_Avoid_: theme switcher, skin menu

**Appearance Mode**:
The user's color-scheme selection: system, light, or dark.
_Avoid_: theme, skin, palette

**Brand Area**:
The top section of the main surface displaying the product logo, name, summary, and appearance control.
_Avoid_: header, banner

**Candidate Resource**:
An identified media item available for inspection or download in the TUI.
_Avoid_: downloaded file

**Resource Title**:
The real name of a **Candidate Resource** extracted from API payloads, response headers, HTML, or readable URL filenames, used for display and file naming; falls back to type, business domain, and short ID when absent.
_Avoid_: URL filename, hash name, fallback summary

**Attributed Candidate**:
A **Candidate Resource** whose request has a page-frame Referer matching the **Target AppID**.
_Avoid_: safe candidate, trusted media

**Unattributed Candidate**:
A **Candidate Resource** that cannot be strictly attributed to the **Target AppID** but is collected by media type or unknown-file fallback; downloadable, but excluded from target candidate counts.
_Avoid_: junk candidate, stray resource, unowned media

**Downloaded Candidate**:
A **Candidate Resource** successfully saved into the **Target Directory**.
_Avoid_: completed item, cached item

**Direct Video**:
A media URL that can be downloaded directly as a local video file.
_Avoid_: normal video, MP4

**Direct Audio**:
A media URL that can be downloaded directly as a local audio file.
_Avoid_: audio track, recording, transcoded audio

**HTTP-FLV Live Stream**:
Continuous FLV live media delivered over a long-lived HTTP connection with no fixed length or end; listed as live stream, continuously recorded on download, and saved as `.flv` when stopped.
_Avoid_: normal video, mp4, m3u8 live, replay

**Suspected Live Stream**:
A candidate inferred from a `.flv` URL before response confirmation; may turn out to be a finite video file.
_Avoid_: confirmed live, all FLV files

**Live Recording**:
Continuous downloading of an **HTTP-FLV Live Stream** saved until stopped by the user.
_Avoid_: caching, transcoding, replay download

**Segmented Media**:
Media described by an m3u8 playlist and composed of multiple segments (video or audio, VOD or live); this category itself does not imply continuous live recording.
_Avoid_: streaming media, chunked video, m3u8 (as UI tab name)

**Downloadable Segmented Media**:
An m3u8 resource whose playlist has been observed with replayable URLs and headers.
_Avoid_: cached m3u8, usable link

**Local Proxy**:
The loopback HTTP/HTTPS transparent forwarding and passive observation service; dynamically issues leaf certificates from the local root CA and passes observed traffic to **Media Sniffing** without modifying, blocking, or forging traffic.
_Avoid_: interceptor, proxy plugin, capture engine

**Media Sniffing**:
Discovering **Candidate Resources** from desktop WeChat Mini Program network activity.
_Avoid_: packet capture, downloading

**Program Directory**:
The read-only install or extraction directory containing executables, **Bundled FFmpeg**, and distribution notices, separate from user config, state, and downloads.
_Avoid_: portable app dir, package dir, current working directory

**Data Directory**:
The single local root holding config, state, logs, root CA material, **Managed FFmpeg**, and default **Download Directory**. Resolves **Installed Mode** only when no `data/` exists beside the binary.
_Avoid_: config dir, cache dir, state dir

**Portable Mode**:
Self-contained mode locked whenever `data/` exists beside the **Program Directory**. `data/` must be a writable regular directory; symlinks, Windows reparse points/junctions, non-directories, or permission failures abort startup.
_Avoid_: green edition, single-folder mode

**Installed Mode**:
Separated mode used when package managers or install scripts remove bundled `data/`, storing the **Data Directory** under `~/.wx-mini-video/` so upgrades preserve user data.
_Avoid_: global mode, system mode

**Download Directory**:
Root directory holding only finished downloaded media and segment temp files; defaults under the **Data Directory** or can be customized in config.
_Avoid_: output dir, save path, runtime dir

**Target Directory**:
Subdirectory under the **Download Directory** named by **Target AppID** containing that Mini Program's downloads.
_Avoid_: Mini Program folder, bucket dir

**Resource Category Directory**:
Typed subdirectories under the **Target Directory**: images, videos, audio, live streams, segmented media, and other.
_Avoid_: type folder, category bucket

**Bundled FFmpeg**:
FFmpeg shipped inside the **Complete Bundle** under the **Program Directory**; preferred first, falling back to **Managed FFmpeg** if missing or damaged.
_Avoid_: built-in ffmpeg, system ffmpeg

**Managed FFmpeg**:
FFmpeg downloaded and stored by the tool inside the **Data Directory**, used only as fallback when **Bundled FFmpeg** is missing or damaged.
_Avoid_: system ffmpeg, PATH ffmpeg

**Complete Bundle**:
The sole distribution archive for Windows and macOS, bundling **Bundled FFmpeg** for **Segmented Media** and ready to run in **Portable Mode** after extraction.
_Avoid_: offline edition

**Build Staging Directory**:
Exclusive workspace for a single build's compilation, assembly, and verification; unverified files are never distributed from here.

**Build Output Directory**:
Contains only the verified **Complete Bundle** and checksum manifest for the latest successful build, free of caches, intermediates, runtime data, or prior outputs.
