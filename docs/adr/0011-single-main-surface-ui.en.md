# Switch TUI to a Branded Single Main Surface and Remove Mini Program Name

[简体中文](0011-single-main-surface-ui.md)

Status: Implemented and automated regression tests passed (2026-10-25); on-device acceptance pending. Subsequent same-day revisions follow archived requirement specs, with implementation notes recorded at the end. Visual style, icon palette, flat buttons across the UI, and **Business Domain Hints** were amended by [ADR 0014](0014-purple-flat-ui-and-readable-names.en.md).

## Context

The `v0.1.9` TUI used three separate screens (AppID input, Mini Program discovery, media list), a dense plain-text table, and persistent detail/log panes. Although information-dense, it lacked a **Brand Area**, light/dark modes, mouse interaction, and visual breathing room; rune-based column padding misaligned mixed CJK/ASCII text, and tabs competed with shortcut hints in the header. With hundreds of candidates, the interface lacked a stable, recognizable layout skeleton.

Since `v0.1.x`, "Mini Program name" appeared only in the header, discovery list, and filenames: it never participated in attribution, was never persisted, could not be fetched automatically, displayed "name unrecognized" by default, and forced an extra confirmation step to fill in after picking a Mini Program. Its recognition benefit did not justify the workflow and data-model complexity.

The external reference project `wechat-channels-downloader` (Textual/Python) demonstrated another terminal UI paradigm: a branded header, gradient divider, generous whitespace, system-following light/dark modes, clickable buttons, and focused feedback. While proving a terminal app can have clear visual hierarchy, its single-input/single-result flow differs from our "select target, browse many candidates, download selectively" workflow, so its layout could not be copied verbatim.

## Decision

- **Single main surface + unified Target Selector**: Keep the **Brand Area**, main region, and footer permanently mounted. Co-locate manual AppID input and the **Discovered List** inside the **Target Selector**, removing `Ctrl+D` mode switching. Confirming a target collapses the **Target Selector** into the **Target Bar** above tabs, candidate table, and status line; changing targets re-expands the same area cancellably, clearing attributed candidates only upon confirming a new target.
- **Auto-discover on startup**: Launch the **Local Proxy** and **Mini Program Discovery** automatically on start, reusing existing certificate checks and OS authorization flows. Discovered items only populate the list—never auto-confirming, overwriting typed input, or stealing focus—and proxy settings restore on exit. `target.appID` continues only to prefill input.
- **Reference-aligned visual baseline**: Align the **Brand Area**, green light/dark palettes, spacing, gradient divider, **Appearance Dropdown**, buttons, and footer with `wechat-channels-downloader` controls while devoting the main region to target selection and large candidate lists.
- **Reuse existing logo assets**: Use the reference PNG, ICO, and ICNS assets for TUI, Windows `.exe`, and macOS `.app` icons while retaining our project name and repository link. Probe Sixel/Kitty and half-block capabilities before startup, keeping a usable fallback when graphics protocols are unavailable.
- **Keyboard and button parity**: Provide clickable buttons paired with shortcut labels sharing unified state logic for download, stop, details, logs, clear, refresh, open folder, change target, quit, and confirmation/error dialogs. Use fixed category keys `1 All / 2 Images / 3 Videos / 4 Audio / 5 Live / 6 Segmented` (defaulting to All); treat single-key bindings as text while input is focused.
- **Remove Mini Program name**: Delete `Target.Name`, `Candidate.AppName`, the `target.name` config key, and all name input/display/confirmation steps. AppID becomes the sole target identifier, and filenames switch to date + candidate ID (see [ADR 0012](0012-per-appid-download-layout.en.md)).
- **Preserve sniffing and attribution rules**: Keep strict target attribution and inline type-merging of **Unattributed Candidates** unchanged ([ADR 0008](0008-target-attribution.en.md)).

## Alternatives Considered

- **Reskin only (new colors/spacing while keeping three screens and dense tables)**: Smallest change, but leaves multi-screen jumping and post-discovery name prompts intact, missing the UX goal.
- **Rewrite in Textual/Python**: Closest visually to the reference project, but throws away single-binary distribution, Windows cert/UAC handling, system proxy integration, and macOS packaging at unacceptable cost and risk.
- **Keep Mini Program name while redesigning UI**: Adds confirmation friction, config surface, and doc bloat without participating in attribution or persistence; user explicitly asked to remove it.
- **Separate pages/modes for discovery vs manual input**: Forces back-and-forth switching; a unified collapsible **Target Selector** preserves table space once confirmed.

## Consequences

- TUI rendering shifts from string concatenation to measured component layout; existing `View()` assertions and README screenshots must be rewritten/recaptured.
- Theming, appearance persistence (`downloads/ui.json`), OS light/dark detection, mouse hit-testing, and responsive breakpoints become new surface area.
- `target.name` is removed from config templates and schema; legacy YAML keys are ignored without migration.
- Logo and app-icon integration span TUI rendering, Windows resources, and macOS bundle metadata; both native graphics and fallback rendering require verification.
- Hover styles must never alter single-line region width or height; automated tests must verify enter/leave stability and button/shortcut parity alongside manual terminal resize, scroll, and overlay checks.
- Bump version to `0.2.0` and update README, knowledge docs, and `CHANGELOG`.

## Implementation Notes (2026-10-25)

- Post-review adjustments: retain small logo from `60×20` upward; from `80×24` upward use paneled backgrounds, centered text, and bordered buttons at least 16 columns wide, keeping footer Quit bordered at all sizes. Keep Refresh/Retry and Open Folder visible in the target area; mouse wheel scrolls the candidate viewport without moving selection, while keyboard navigation repositions selection.
- Single main surface, unified **Target Selector**, and auto-discovery on startup implemented: `target.appID` only prefills input while active target starts empty until confirmed (`SetTarget`); the **Discovered List** preserves selection identity by AppID without stealing focus or overwriting input.
- Removed `Ctrl+D` mode switching and target-selection overlay; AppID input and **Discovered List** coexist directly.
- Source-aware confirmation: pressing Enter in the input box confirms typed text; Enter in the list confirms the highlighted item; clicking Confirm prefers an explicitly selected discovered item, reverts to input priority after further typing, and falls back to the highlighted list item when input is empty. Mouse clicks on Confirm/Cancel execute immediately regardless of keyboard focus. Single-letter shortcuts act as text in input; `Ctrl+R` triggers retry.
- **Appearance Dropdown** implemented on the right of the **Brand Area** (reachable via Tab from the **Target Selector**): `←/→` cycles modes, `Enter`/click opens, `↑/↓` + `Enter` or click selects, `Esc` closes; clickable in media view; `←/→` edits text while input is focused.
- Expanded categories to `1 All / 2 Images / 3 Videos / 4 Audio / 5 Live / 6 Segmented` defaulting to All; Live is its own tab mutually exclusive with Video, and m3u8 displays as **Segmented Media** (see [ADR 0012](0012-per-appid-download-layout.en.md) and [ADR 0013](0013-live-stream-recording.en.md)).
- Action buttons, footer buttons, clickable overlays, hover size stability, and automated regressions implemented across 12 UI states × `110×40`, `80×24`, `60×20`, asserting physical line count, display width per line, and hit-box stability.
- Follow-up review fixed missing main-region row offset in target-area hit-testing; wired PNG/ICO/ICNS into TUI, `.exe`, and `.app`. Doc previews are captured from actual `View` output.
- Deferred items: Windows deep-path length protection noted in [ADR 0012](0012-per-appid-download-layout.en.md) was not added in this round; real WeChat, Windows Terminal resize/scroll, and real macOS verification remain pending manual acceptance.
