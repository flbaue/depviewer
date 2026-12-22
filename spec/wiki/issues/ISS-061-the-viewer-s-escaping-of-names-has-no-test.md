---
id: ISS-061
type: issue
title: The viewer's escaping of names has no test
status: open
created: 2026-12-22
updated: 2026-12-22
sources: []
related: []
tags: [issue]
severity: minor
kind: gap
category: quality
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The viewer's escaping of names has no test

**What's unresolved.** [[QR-007-names-from-scanned-code-cannot-inject-markup]] requires that no script runs when a scanned name contains markup. No test opens the viewer with such a name, and the page says so under **Coverage**. No Issue or requirement plans the test.

**Affects.** [[QR-007-names-from-scanned-code-cannot-inject-markup]], [[CC-004-names-from-scanned-code-are-untrusted]], [[BB-013-viewer]]. The redesign ([[RDM-019-m12-viewer-redesign]]) rewrites most places that insert names.

**Context / evidence.** Found by the inspect of 2026-12-22. `internal/cli/html_test.go` checks that a view name cannot close the script element, and `internal/jsonv/jsonv_test.go` checks the escaping in the JSON. Neither runs the viewer's `esc()`. No spec in `test/ui/` uses a name with markup.

**Options.**
1. Add a UI scenario before the redesign starts. It opens a model whose module, type, member and group are named `<img src=x onerror=…>`, visits the tree, details, references and search, and checks that the names show as text and no script runs (recommended).
2. Add the scenario with the first redesign requirement, [[FR-139-use-the-viewer-with-the-keyboard-and-a-screen-reader]].

**Resolution.**
