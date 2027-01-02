---
id: ISS-177
type: issue
title: Delivered requirements miss what later changes replaced
status: open
created: 2026-12-24
updated: 2027-01-02
sources: []
related: ["[[ISS-020-delivered-requirements-still-state-what-later-requirements-c]]", "[[CON-006-persisted-view-keys-keep-their-meaning]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Delivered requirements miss what later changes replaced

**What's unresolved.** Five delivered requirements do not say what later changes replaced or added. Should they get the note "Changed since delivery", as the maintainer chose in [[ISS-020-delivered-requirements-still-state-what-later-requirements-c]]?

**Affects.** [[FR-037-report-violations-as-text]], [[FR-038-report-violations-as-versioned-json]], [[FR-049-report-violations-as-sarif]], [[FR-107-carry-saved-views-over-to-the-renamed-android-module]], [[FR-116-exclude-folders-from-a-scan]], [[CON-006-persisted-view-keys-keep-their-meaning]].

**Context / evidence.** Read on 2026-12-24 at commit `84049ba`.
- [[FR-037-report-violations-as-text]], [[FR-038-report-violations-as-versioned-json]] and [[FR-049-report-violations-as-sarif]] list what the three reports hold, without the gaps of the scan. [[FR-145-report-the-gaps-of-a-scan-in-check]] added them to all three, and `schema/check-report.schema.json` requires the field `gaps`.
- [[FR-107-carry-saved-views-over-to-the-renamed-android-module]] says in its rationale that [[CON-006-persisted-view-keys-keep-their-meaning]] "asks for a migration in `loadViews()`". Since 2026-12-22 that constraint says that a change needs no migration during the beta.
- [[FR-116-exclude-folders-from-a-scan]], criterion 2, says that a selector cannot name `@acme/core` exactly "until the `@` criterion" of [[FR-027-select-code-by-patterns]] is built. It was built on 2026-12-22 ([[ISS-028-selectors-cannot-name-npm-scoped-modules]]), and `query dependents 'module:@acme/core'` on `test/fixture-ts-mono` now selects the module.

The five requirements are linked from this text only, because a back-link would set off a drift check.

**Options.**
1. Add the note to each page, and confirm the delivery in the same run, because the code does not change. It follows the earlier decision.
2. Leave [[FR-107-carry-saved-views-over-to-the-renamed-android-module]] as it is, because it is `deprecated` and its delivery `removed` since [[FR-156-make-the-viewer-read-only]], and add the note to the other four. (Recommended since 2027-01-02.)
3. Leave all five. A reader of one page alone sees the earlier state.

**Resolution.** Open.
