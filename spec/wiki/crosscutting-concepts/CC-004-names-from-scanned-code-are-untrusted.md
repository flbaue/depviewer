---
id: CC-004
type: crosscutting-concept
title: Names from scanned code are untrusted
status: accepted
created: 2026-11-27
updated: 2026-12-25
sources: ["[[SRC-004-guide-for-ai-coding-agents]]"]
related: ["[[ISS-185-scanned-names-can-add-lines-and-commands-to-text-output]]", "[[ISS-202-jsonv-rawmessage-bypasses-html-escaping]]", "[[CC-010-threat-model]]", "[[ISS-204-viewer-icon-interpolates-node-kind-without-escaping]]", "[[ISS-205-esc-does-not-prevent-css-injection-through-group-colors]]", "[[ISS-206-save-review-dialog-interpolates-change-kind-without-escaping]]", "[[ISS-210-action-annotate-output-runs-outside-stop-commands]]", "[[ISS-211-mcp-tool-results-return-untrusted-names-prompt-injection]]", "[[ISS-212-example-hook-script-processes-untrusted-output-with-awk]]"]
tags: [crosscutting-concept]
category: safety-security
applies-to: ["[[BB-013-viewer]]", "[[BB-016-go-scanner-core]]"]
drivers: ["[[QR-007-names-from-scanned-code-cannot-inject-markup]]"]
decisions: []
state: current
superseded-by:
---

# Names from scanned code are untrusted

> follows [[arc42]] (section 8)

## Concept


- Everything the viewer inserts with `innerHTML` goes through `esc()`.
- The scanner core's JSON writer (`internal/jsonv`) escapes `<`, `>` and `&` in the embedded model, so the data cannot close the `<script>` element.
- A line break in a name is a space in all text output: the log of a scan, the text report of `check` and the text of `query`, `describe` and `init`. The core and the extractors replace it where they write a line. JSON output keeps the name.
- The text report can start a line with a path that starts with `::`, which GitHub reads as a command. The action of depviewer stops the commands while it prints, and `docs/code-review.md` says how another job does so.
- Names are never interpolated raw into markup, whether they come from scanned code or from user input such as group names.
