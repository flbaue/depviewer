---
id: ISS-189
type: issue
title: Save rounds long numbers and can overwrite a change to them
status: open
created: 2026-12-27
updated: 2026-12-27
sources: []
related: ["[[BB-018-edit-server]]"]
tags: [issue]
severity: minor
kind: contradiction
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Save rounds long numbers and can overwrite a change to them

**What's unresolved.** *Save* in edit mode rounds numbers beyond about 16 digits in fields depviewer does not know. It also overwrites, without a word, a change of such a number that another program made meanwhile. The requirement allows neither. Should the code or the requirement change?

**Affects.** [[FR-153-save-the-draft-to-the-architecture-file]], [[QR-016-developers-and-agents-take-over-each-other-s-work-without-lo]], [[CON-004-the-architecture-file-is-json-and-a-superset-of-the-views-format]], [[BB-018-edit-server]], [`docs/edit-mode.md`](https://github.com/flbaue/depviewer/blob/f86129e74ebf3b7b5d36141d807d041ad98c8da6/docs/edit-mode.md?plain=1#L69).

**Context / evidence.** Read and tried on 2026-12-27 at commit [`f86129e`](https://github.com/flbaue/depviewer/commit/f86129e74ebf3b7b5d36141d807d041ad98c8da6).

- **One side.** [[FR-153-save-the-draft-to-the-architecture-file]]: "fields the app does not know, such as those of a later version, and `exclude` are kept", and "When the file changed since it was opened or saved, by an agent or an editor, *Save* does not write." [[QR-016-developers-and-agents-take-over-each-other-s-work-without-lo]]: "No change is lost or undone unless one of them chose that."
- **The other side.** [`docs/edit-mode.md`](https://github.com/flbaue/depviewer/blob/f86129e74ebf3b7b5d36141d807d041ad98c8da6/docs/edit-mode.md?plain=1#L69): "Long numbers in fields depviewer does not know are rounded beyond about 16 digits." The delivery [PR #165](https://github.com/flbaue/depviewer/pull/165) names this as a limitation. The requirement does not.
- **Rounding, tried.** A file with `"note": 12345678901234567890` in the root was opened with `depviewer edit`, a group was renamed and the draft saved. The file then had `12345678901234567000`.
- **A lost change, tried.** Before that save, another program changed the number to `12345678901234567891`. *Save* listed no change, answered that it had saved, and the new number was gone. Neither the docs nor the PR name this case.
- **Cause.** [`internal/jsonv`](https://github.com/flbaue/depviewer/blob/f86129e74ebf3b7b5d36141d807d041ad98c8da6/internal/jsonv/jsonv.go#L117) reads every number as a `float64`. *Save* sees that the text of the file changed, but [`arch.Compare`](https://github.com/flbaue/depviewer/blob/f86129e74ebf3b7b5d36141d807d041ad98c8da6/internal/arch/compare.go#L42) compares the parsed values, which are equal, so it goes on to write ([`internal/cli/editsave.go:50`](https://github.com/flbaue/depviewer/blob/f86129e74ebf3b7b5d36141d807d041ad98c8da6/internal/cli/editsave.go#L50)). Numbers inside a view also pass through the page, where JavaScript rounds them the same way.

It is rare: no field depviewer knows holds such a number. It matters for ids and time stamps that other tools add.

**Options.**
1. Keep numbers as they are written, in the core and for the views the page sends back, and compare them as written. (Recommended for the lost change at least: the rest of the requirement promises that nothing is lost silently.) The core's JSON reader is shared, so this needs the regression comparison.
2. When the text of the file changed and the comparison finds no entry, but a number cannot be kept exactly, refuse to save and say why. The rounding without an outside change stays.
3. Accept both. [[FR-153-save-the-draft-to-the-architecture-file]] then names the limit, and [`docs/edit-mode.md`](https://github.com/flbaue/depviewer/blob/f86129e74ebf3b7b5d36141d807d041ad98c8da6/docs/edit-mode.md?plain=1#L69) adds the lost change. The requirement is delivered, so the same run confirms its delivery.

**Resolution.** Open.
