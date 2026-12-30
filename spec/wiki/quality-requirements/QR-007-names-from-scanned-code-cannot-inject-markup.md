---
id: QR-007
type: quality-requirement
title: Names from scanned code cannot inject markup
status: review
created: 2026-11-27
updated: 2026-12-29
sources: ["[[SRC-004-guide-for-ai-coding-agents]]"]
related: ["[[ISS-019-architecture-and-term-pages-still-call-delivered-work-planne]]", "[[CC-010-threat-model]]", "[[ISS-204-viewer-icon-interpolates-node-kind-without-escaping]]", "[[ISS-205-esc-does-not-prevent-css-injection-through-group-colors]]"]
tags: [quality-requirement]
dimensions: [secure]
priority: must
testable: true
---

# Names from scanned code cannot inject markup

**Q42 dimensions.** Secure.

Names come from scanned code and user input, so they are never trusted.

**Scenario (Q42 quality scenario).**  <!-- follows [[Q42]], https://quality.arc42.org -->
- **Source.** A scanned project.
- **Stimulus.** Contains a name such as `</script><img src=x onerror=alert(1)>`.
- **Environment.** The viewer opened from `file://`.
- **Response.** The name shows as text.
- **Measure.** No script runs and the embedded data does not close the `<script>` element.

**Applies to.** [[BB-013-viewer]], [[CC-004-names-from-scanned-code-are-untrusted]].
**Tensions.** None known.

**Coverage.** `internal/cli/html_test.go` checks that a view name containing `</script>` cannot close the script element. `internal/jsonv/jsonv_test.go` checks escaping of `<`, `>` and `&`. `test/ui/untrusted.spec.js` opens a model and views with markup in every name, visits the tree, details, references and search, and fails when `esc()` escapes nothing. `test/ui/untrusted-files.spec.js` puts markup in the other fields of a model and a views file, violations included.
