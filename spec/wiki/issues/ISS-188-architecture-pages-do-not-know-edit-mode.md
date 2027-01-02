---
id: ISS-188
type: issue
title: Architecture pages do not know edit mode
status: resolved
created: 2026-12-26
updated: 2027-01-02
sources: []
related: ["[[BB-013-viewer]]"]
tags: [issue]
severity: minor
kind: gap
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# Architecture pages do not know edit mode

**What's unresolved.** [[FR-150-open-a-project-in-edit-mode]] is delivered, so depviewer now has a web server. Several architecture pages still describe the viewer only as a file. Should they be completed now, or when edit mode is finished?

**Affects.** [[BB-013-viewer]], [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]], [[SOL-003-zero-setup-and-small-enough-to-inspect]], [[DN-001-developer-machine]], [[DN-005-web-browser]], [[DN-007-depviewer-process]].

**Context / evidence.** Read on 2026-12-26 at commit `507c1dc`.

- **A third marker.** [[BB-013-viewer]] and [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]] name the markers `/*DEPS_DATA*/null` and `/*DEPS_VIEWS*/null`, and [[SOL-003-zero-setup-and-small-enough-to-inspect]] says that the scanner "replaces two markers". `viewer/25-edit.js` now has `/*DEPS_EDIT*/null`, which `depviewer edit` replaces (`internal/cli/editapp.go:14`). `scripts/check/basics.sh` checks all three.
- **The connection to the browser.** [[DN-001-developer-machine]] connects to [[DN-005-web-browser]] only by `file://`. [[DN-007-depviewer-process]], which runs the server, has no connection to the browser and does not host [[BB-018-edit-server]].
- **Browser storage.** [[DN-005-web-browser]] says that the browser "keeps views in localStorage". In edit mode the viewer neither reads nor writes stored views (`viewer/20-data.js:151` and `193`).
- **Done with [[FR-156-make-the-viewer-read-only]]** (2027-01-01): [[BB-013-viewer]] names the third marker, and [[DN-005-web-browser]] the connection and what the browser stores. The other four pages are open.

[[BB-018-edit-server]] and [[BB-016-go-scanner-core]] are up to date.

**Options.**
1. Complete the four open pages now. (Recommended: the server runs today, and the deployment view is where a reader looks for an open port.) Those that are `accepted` go back to `review`.
2. Leave them. [[FR-156-make-the-viewer-read-only]], which this option waited for, is delivered and completed only the other two.

**Resolution.** Option 1, decided by the maintainer on 2027-01-02: [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]] and [[SOL-003-zero-setup-and-small-enough-to-inspect]] name the third marker, [[DN-007-depviewer-process]] hosts [[BB-018-edit-server]] and connects to the browser, and [[DN-001-developer-machine]] names the port. The accepted pages are back in `review`.
