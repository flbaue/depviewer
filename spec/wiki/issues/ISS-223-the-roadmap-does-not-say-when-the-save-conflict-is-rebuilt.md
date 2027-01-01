---
id: ISS-223
type: issue
title: The roadmap does not say when the save conflict is rebuilt
status: resolved
created: 2027-01-01
updated: 2027-01-01
sources: ["[[SRC-078-chat-the-built-steps-of-m13-to-revisit]]"]
related: ["[[RDM-020-m13-edit-mode]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-01
---

# The roadmap does not say when the save conflict is rebuilt

**What's unresolved.** The maintainer decided on 2026-12-31 how a user answers a save conflict. [[FR-153-save-the-draft-to-the-architecture-file]] says so, but its code is still the earlier one. No page says which step of m13 rebuilds it. Which one does?

**Affects.** [[RDM-020-m13-edit-mode]], [[FR-153-save-the-draft-to-the-architecture-file]], [[FR-155-rescan-in-edit-mode]], [[FR-158-review-changes-to-the-architecture-one-by-one]].

**Context / evidence.** Read on 2027-01-01 at commit `7d0b898`.

- **What is missing.** The answers are still one step, and answers that make no valid file are refused ([`docs/edit-mode.md`](https://github.com/flbaue/depviewer/blob/7d0b898/docs/edit-mode.md), section Save). The requirement now asks for one step per answer, and for an answer that needs another one to name it. Two criteria are new. The page is `outdated`, which is right.
- **Who builds it.** [PR 178](https://github.com/flbaue/depviewer/pull/178) says that the new list "comes with FR-158". Neither [[FR-158-review-changes-to-the-architecture-one-by-one]] nor the order in [[RDM-020-m13-edit-mode]] says so. The criteria of [[FR-158-review-changes-to-the-architecture-one-by-one]] do not cover a save conflict.
- **The step in between.** [[FR-155-rescan-in-edit-mode]] comes next and "offers the choices of" [[FR-153-save-the-draft-to-the-architecture-file]]. In the present order it is built on the earlier list.

The outdated requirement is linked from this text only, because a back-link would add to its diff.

**Options.**
1. Say in [[RDM-020-m13-edit-mode]] that the PR of [[FR-158-review-changes-to-the-architecture-one-by-one]] also rebuilds the save conflict and then checks [[FR-153-save-the-draft-to-the-architecture-file]] again. [[FR-155-rescan-in-edit-mode]] uses the earlier list until then. (Recommended: it is what PR 178 planned, and both use one list.)
2. Move [[FR-158-review-changes-to-the-architecture-one-by-one]] before [[FR-155-rescan-in-edit-mode]], so that the rescan uses the new list from the start.
3. Rebuild the save conflict in a PR of its own before [[FR-155-rescan-in-edit-mode]].

**Resolution.** Option 1, decided on 2027-01-01 ([[SRC-078-chat-the-built-steps-of-m13-to-revisit]], closing round, question 3): the PR of [[FR-158-review-changes-to-the-architecture-one-by-one]] also rebuilds the save conflict, and [[RDM-020-m13-edit-mode]] says so.
