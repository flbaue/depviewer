---
id: ISS-175
type: issue
title: The usage guide says the viewer cannot group a type on its own
status: resolved
created: 2026-12-24
updated: 2027-01-02
sources: []
related: ["[[QR-014-the-viewer-ci-and-agents-agree-on-groups-and-rule-violations]]"]
tags: [issue]
severity: minor
kind: contradiction
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# The usage guide says the viewer cannot group a type on its own

**What's unresolved.** `docs/usage.md` denies something the viewer does since `v0.6.0`. Should the sentence go?

**Affects.** `docs/usage.md`, [[FR-132-group-types-independently-in-the-viewer]], [[QR-014-the-viewer-ci-and-agents-agree-on-groups-and-rule-violations]].

**Context / evidence.** Read on 2026-12-24 at commit `84049ba`.
- One side. `docs/usage.md:166-168`, section "Which group an element is in", says that a type can be assigned on its own, and then: "`check` uses these, but the viewer places types with their file."
- The other side. [[FR-132-group-types-independently-in-the-viewer]] is delivered and says that the viewer places each type in the group that `check` selects. `docs/viewer.md:155-159` describes dragging a type onto a group, and `test/ui/types.spec.js` tests it.

**Options.**
1. Say that `check` and the viewer both use these, and link to `docs/viewer.md`. (Recommended.)
2. Delete the sentence.

**Resolution.** Option 1, decided by the maintainer on 2027-01-02: `docs/usage.md` says that `check` and the viewer both use a type's own assignment, and links to `docs/viewer.md`.
