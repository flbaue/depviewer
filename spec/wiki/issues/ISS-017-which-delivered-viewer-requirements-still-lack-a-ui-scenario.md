---
id: ISS-017
type: issue
title: Which delivered viewer requirements still lack a UI scenario?
status: resolved
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]"]
related: ["[[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]]", "[[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-06
---

# Which delivered viewer requirements still lack a UI scenario?

**What's unresolved.** The measure of [[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]] asks for at least one UI scenario for each delivered viewer requirement it names, and for the scenarios of [[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]] in light, dark and at 320 CSS pixels. Most of the named requirements have no scenario, and no scenario runs in dark or at 320 pixels.

**Affects.** [[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]], [[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]] and the delivered viewer requirements [[FR-014-roll-up-dependencies-of-collapsed-rows]], [[FR-015-levelize-and-sort-siblings]], [[FR-016-highlight-cycles]], [[FR-017-show-details-and-jump-to-references]], [[FR-018-find-elements-by-name]], [[FR-019-show-or-hide-tests-externals-and-parent-dependencies]], [[FR-020-open-a-model-in-the-viewer]], [[FR-021-draw-the-architecture-as-views-and-groups]], [[FR-022-create-views-and-nested-groups]], [[FR-068-show-the-kind-and-language-of-every-row]].

**Context / evidence.** The inspect on 2026-12-06 found scenarios in `test/ui/` only for [[FR-011-record-the-provenance-of-every-language-and-module]], [[FR-023-assign-code-to-groups]], [[FR-024-share-views-as-a-file]] and [[FR-040-show-rule-violations-in-the-viewer]] to [[FR-043-keep-rules-and-patterns-on-export]]. Two of them store views in the browser, reload the page and check what comes back, which covers the restore from browser storage of [[CC-008-themes-and-browser-storage-in-the-viewer]]. `test/ui/playwright.config.js` sets one viewport of 1400 by 1000 pixels in light. The `browser` step of `check.sh` loads the viewer in headless Chrome and checks rows and arcs, but clicks nothing.

**Options.**
1. Write the missing scenarios and run them in light, dark and at 320 pixels, in one `implement` run or several. QR-010 stays as it is.
2. Narrow the measure to requirements delivered after QR-010, and treat the older ones as covered by the `browser` step until they change.

**Resolution.** Option 1, chosen by the maintainer on 2026-12-06. `test/ui/explore.spec.js` and `test/ui/open.spec.js` check the criteria of FR-014 to FR-020, FR-022 and FR-068. The feature FR-021 counts through its children FR-022 to FR-024. And `test/ui/narrow.spec.js` runs the measure of [[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]] in light and dark at 320 CSS pixels.
