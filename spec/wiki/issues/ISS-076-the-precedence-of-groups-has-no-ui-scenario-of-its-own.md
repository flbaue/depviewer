---
id: ISS-076
type: issue
title: The precedence of groups has no UI scenario of its own
status: open
created: 2026-12-23
updated: 2026-12-23
sources: []
related: ["[[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The precedence of groups has no UI scenario of its own

**What's unresolved.** [[FR-028-decide-each-elements-group-by-precedence]] is delivered and names the viewer, but no UI scenario names it. Does an existing one count?

**Affects.** [[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]], [[FR-028-decide-each-elements-group-by-precedence]].

**Context / evidence.** Read on 2026-12-23 at commit `b8227a4`.
- [[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]] requires at least one scenario for each delivered requirement with [[BB-013-viewer]] in `building-blocks:`. [[FR-028-decide-each-elements-group-by-precedence]] is the only one that no file in `test/ui/` names. [[ISS-017-which-delivered-viewer-requirements-still-lack-a-ui-scenario]] did not list it.
- The scenario "FR-041: patterns and manual assignments at different levels place files as check does" in `test/ui/rules.spec.js` checks a manual assignment against patterns, and an exclusion with `!`. It does not check that the group listed first wins when two patterns select one element, the first criterion of [[FR-028-decide-each-elements-group-by-precedence]].
- `test/checks/viewer_decide.mjs` compares the viewer's `decide()` with the core, without a browser.

**Options.**
1. Name [[FR-028-decide-each-elements-group-by-precedence]] in the title of that scenario, and add the case of two patterns that select one element. (Recommended: small, and the measure of [[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]] is met as written.)
2. Let `viewer_decide.mjs` count, and say so in [[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]]. No new test, but the measure gets an exception.

**Resolution.** Open.
