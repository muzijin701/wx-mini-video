# Modern Purple Flat UI, Business Domain Hints, and Readable Resource Naming

[简体中文](0014-purple-flat-ui-and-readable-names.md)

Status: Implemented (2026-11-26). Amends [ADR 0011](0011-single-main-surface-ui.en.md) (visual style, icon source and removal of custom ASCII drawing, flat buttons across the UI, and readable Mini Program hints) and [ADR 0012](0012-per-appid-download-layout.en.md) (file naming with real **Resource Titles**).

## Context

1. Real-machine screenshots of the `v0.2.0` green palette and 3-line ASCII bordered buttons exposed multiple rendering defects and wasted vertical space:
   - **Appearance Dropdown** items used `Padding(0, 1)`, exceeding inner width by 2 columns and pushing the right border `│` outside the panel.
   - Dark-mode bordered buttons/inputs omitted `BorderBackground`, and unstyled spaces between buttons/tabs leaked the terminal's default background color.
   - `composeOverlayRow` emitted `\x1b[0m` at overlay boundaries, resetting background colors and leaving a vertical strip of default terminal background to the right of overlays.
   - Opening the log overlay only called `painter.SetEnabled(false)` without clearing previously rendered Sixel pixels, leaving half a green logo bleeding over the top of the overlay.
   - Main-region width was computed as `width - 2*ContentLeft` while drawing started at `BrandPadX + ContentLeft`, shifting content visibly right (10 columns left margin vs 2 right).
   - Eight 3-line buttons in the media view wrapped across 6 rows, disabled and normal states looked nearly identical, "Change Target · s" was duplicated in both the **Target Bar** and **Action Button Bar**, and light-mode `#88a28c` looked dull.
2. UI labels and saved filenames relied heavily on raw AppIDs, MD5/UUID hashes, and stream IDs: a pure HTTPS proxy cannot directly obtain official Chinese Mini Program names, and JSON title extraction covered only 7 fields without inspecting HTTP `Content-Disposition` or H5 `<title>`, leaving many titled resources displayed as `-` or opaque hashes.

## Decision

- **Purple modern flat visual system (amends [ADR 0011](0011-single-main-surface-ui.en.md))**: Replace the reference green palette and 3-line bordered buttons with high-contrast purple light (crisp lavender-white) and deep-purple dark **Appearance Modes**, fixing all 5 rendering bugs above.
- **Unified 1-line flat color-block buttons (amends [ADR 0011](0011-single-main-surface-ui.en.md))**: Convert the **Action Button Bar**, **Target Selector** buttons, footer "Quit · Ctrl+Q", and confirmation dialog buttons to borderless 1-line flat color blocks (saturated purple primary, soft purple secondary, low-contrast disabled). Remove the duplicate "Change Target" button from the **Action Button Bar**. Preserve `110×40`, `80×24`, and `60×20` breakpoints, hover width/height stability, and shortcut parity.
- **Adopt the maintainer's rounded-frame full-body purple tabby logo and remove custom drawing code (amends [ADR 0011](0011-single-main-surface-ui.en.md))**: Use the maintainer's existing rounded-square full-body logo (`logo-primary-light.png` / `logo-primary-dark.png`), tightly cropped and packaged as dual-theme TUI PNGs (`assets/logo-light.png` / `assets/logo-dark.png`), 7-frame Windows `.ico`, and macOS `.icns`. Scale the TUI logo dynamically to 3–7 rows by window height (vertically centering adjacent brand text), and delete `internal/tui/ui/brandmark.go`, `build/logoprobe/`, and the old green `assets/logo.png`. Fall back cleanly to plain text in terminals without graphics protocol support.
- **Automatic Business Domain Hints only (amends [ADR 0011](0011-single-main-surface-ui.en.md))**: Automatically infer common **Business Domain Hints** from each AppID's traffic (filtering generic WeChat infrastructure domains) for display in the **Discovered List** and **Target Bar**. Do not add manual alias editing/persistence or read/decrypt local desktop WeChat data. Strict attribution and `downloads/<Target AppID>/` **Target Directory** naming remain unchanged.
- **Two-tier Candidate Resource display**:
  1. Prefer real **Resource Titles**: expand Chinese JSON title keys (with parent-object inheritance), parse HTTP `Content-Disposition` filenames, extract H5 `<title>`, and decode UTF-8 Chinese segments in URL paths.
  2. When no real title exists (e.g., pure CDN hashes or numeric paths), show a semantic fallback summary plus live quality (e.g., `Cover · eastbuy.com`, `Live · FHD · 7559…3600`), keeping raw hashes and full URLs in the detail drawer.
- **Readable disk file naming with titles and domains (amends [ADR 0012](0012-per-appid-download-layout.en.md))**:
  - Prefer a real **Resource Title**, then a readable non-hash, non-generic URL filename (sanitized and truncated to ~40 characters to avoid overly long paths); never write generic UI summaries (like `MP4 Video · eastbuy.com`) into filenames.
  - Regular resources (images, **Direct Video**, **Direct Audio**, **Segmented Media**, other) drop timestamps: `<short-title>_<8-char-candidate-ID>.<ext>` when titled, or `<type-prefix>_<business-domain>_<8-char-candidate-ID>.<ext>` when untitled (omitting domain if unavailable).
  - **Live Recordings** (**HTTP-FLV Live Streams**) retain timestamps because one stream may be recorded repeatedly under the same candidate ID: `<short-title>_<timestamp>_<8-char-candidate-ID>.flv`, or `直播_<business-domain>_<timestamp>_<8-char-candidate-ID>.flv` (omitting domain if unavailable).
  - Keep `_<8-char-candidate-ID>` for collision safety and `.part` resume lookup; `downloads/<Target AppID>/<Resource Category Directory>/` layout and `history.jsonl` semantics remain unchanged.

## Alternatives Considered

- **Keep the green palette and reference logo, fixing only alignment/bleed bugs**: Leaves dull light colors, bulky 3-line buttons, and dated aesthetics unresolved.
- **Flatten only the Action Button Bar while keeping 3-line borders on Quit and dialogs**: Produces inconsistent chrome and retains dark-mode border bleed and wasted rows.
- **Add manual local aliases or scrape WeChat window titles / decrypt `.wxapkg`**: Adds config/UI state or fragile client-version-dependent platform hacks; automatic **Business Domain Hints** give core recognition clues at zero interaction cost.
- **Display truncated hashes when untitled**: Forces users to guess resource purpose from meaningless strings instead of readable semantic summaries.
- **Save as `<name>.<ext>` only or drop timestamps for live streams**: Breaks candidate-ID `.part` resume matching and makes repeated recordings of one live stream collide or hard to distinguish.

## Consequences

- Update TUI palettes, styles, button heights, and layout/hover regression tests across `110×40`, `80×24`, and `60×20` to guarantee width and hit-box stability.
- Regenerate **Brand Area** PNGs and Windows/macOS icons, re-verifying with `build/genicon` and `build/verify-macos.py`.
- Expand sniffer and downloader tests for JSON/header/HTML title extraction, live quality labels, filename sanitization/truncation, and titled collision/resume behavior.
- Sync `README.md`, `README.en.md`, knowledge docs, `CHANGELOG`, and documentation screenshots upon completion.
