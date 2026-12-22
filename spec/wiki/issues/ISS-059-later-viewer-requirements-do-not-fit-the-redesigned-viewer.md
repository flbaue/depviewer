---
id: ISS-059
type: issue
title: Later viewer requirements do not fit the redesigned viewer
status: resolved
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[FR-059-diff-two-scans-or-branches]]", "[[FR-120-allow-small-cycles-and-flag-new-dependencies-between-groups]]", "[[FR-140-switch-the-viewer-between-rules-and-cycles]]", "[[FR-141-label-the-arcs-and-rows-that-break-rules]]"]
tags: [issue]
severity: minor
kind: contradiction
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Later viewer requirements do not fit the redesigned viewer

**What's unresolved.** The viewer redesign ([[RDM-019-m12-viewer-redesign]], planned as `v0.6.0`) ships before [[RDM-017-m11-structure-over-time]] (planned as `v0.11.0`). Two requirements of the later release still describe marks for the viewer of today.

**Affects.**
1. [[FR-120-allow-small-cycles-and-flag-new-dependencies-between-groups]] says that the viewer marks the arcs of `no-growth` "as it marks those of `no-cycles`". Under [[FR-141-label-the-arcs-and-rows-that-break-rules]] only the arcs of a broken `no-cycles` rule that point upward count as breaking it. A new dependency in the allowed direction points downward, so `no-growth` would mark none of it, although every new dependency of the pair breaks the rule.
2. [[FR-059-diff-two-scans-or-branches]] says that "the viewer colours added and removed arcs". [[FR-133-show-a-plain-tree-with-captioned-arcs]], [[FR-140-switch-the-viewer-between-rules-and-cycles]] and [[FR-141-label-the-arcs-and-rows-that-break-rules]] give grey, blue and red a meaning in each focus. FR-059 names no colours and no focus. It also names no second sign, which [[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]] requires ("Colour is never the only sign").

**Context / evidence.** Found by the inspect of 2026-12-22, by comparing the pages. None of them is built.

**Options.**
1. Say in FR-120 that every new dependency of a `no-growth` pair is marked like that of any other rule in FR-141. Say in FR-059 in which focus added and removed arcs show, and with which label or line style (recommended: both are changes of text before anyone builds them).
2. Leave both pages and settle it in the readiness check of their implement runs. The contradiction in FR-120 stays until then.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. [[FR-120-allow-small-cycles-and-flag-new-dependencies-between-groups]] marks every new dependency of a `no-growth` pair. [[FR-059-diff-two-scans-or-branches]] names the focus Cycles, the labels and the line styles.
