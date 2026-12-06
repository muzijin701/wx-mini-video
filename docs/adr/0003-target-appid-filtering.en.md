# Strictly Scope Target Mini Program by Explicit Request Source

[简体中文](0003-target-appid-filtering.md)

Status: Amended by [ADR 0008](0008-target-attribution.en.md) (2026-10-25): target attribution remains strictly matched, while media with unknown sources are now included in candidate lists by type marked as unattributed instead of being dropped prior to classification. The original decision context is preserved below.

AppID shifts from a session tag to a target scope: only well-formed WeChat Mini Program Referers that match the **Target AppID** exactly are accepted. Matched JSON APIs can supply image, **Direct Video**, and **Direct Audio** candidates, whereas standalone media with unknown sources are rejected. The user chose to prioritize a clean list—accepting missed media—rather than widening scope via shared CDN domains or cross-request URL correlation. **Mini Program Discovery** only registers Mini Program AppIDs; selecting a target reloads media, and target generation bumps invalidate stale in-flight responses.

When adding **Direct Audio**, direct responses and JSON audio candidates follow the same source admission rules; audio support does not widen source scope.
