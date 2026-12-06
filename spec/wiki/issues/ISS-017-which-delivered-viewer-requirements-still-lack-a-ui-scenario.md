---
id: ISS-017
type: issue
title: Which delivered viewer requirements still lack a UI scenario?
status: open
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]"]
related: ["[[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Which delivered viewer requirements still lack a UI scenario?

**What's unresolved.** The measure of [[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]] asks for at least one UI scenario for each delivered viewer requirement, but most of the ones it names have none.

**Affects.** [[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]], and the delivered viewer requirements [[FR-014-roll-up-dependencies-of-collapsed-rows]] to [[FR-022-create-views-and-nested-groups]], [[FR-068-show-the-kind-and-language-of-every-row]] and the restore from browser storage in [[CC-008-themes-and-browser-storage-in-the-viewer]].

**Context / evidence.** The inspect on 2026-12-06 found scenarios in `test/ui/` only for [[FR-011-record-the-provenance-of-every-language-and-module]], [[FR-023-assign-code-to-groups]], [[FR-024-share-views-as-a-file]] and [[FR-040-show-rule-violations-in-the-viewer]] to [[FR-043-keep-rules-and-patterns-on-export]]. `check.sh` loads the viewer in headless Chrome and checks rows, arcs and arc geometry, but clicks nothing.

**Options.**
1. Write the missing scenarios, one `implement` run per requirement or one run for all of them. QR-010 stays as it is.
2. Narrow the measure to requirements delivered after QR-010, and treat the older ones as covered by the smoke test until they change.

**Resolution.**
