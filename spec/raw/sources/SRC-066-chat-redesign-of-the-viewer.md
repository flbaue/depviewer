---
id: SRC-066
type: source
title: "Chat: Redesign of the viewer"
status: ingested
created: 2026-12-22
updated: 2026-12-22
tags: [source]
source-type: transcript
origin: "raw/ingested/2026-12-22-viewer-redesign.md"
captured: "2026-12-22"
sha256: 2faf7721ee2c798cdeacb9a9cff6d7b4ad5e7d44b9fbe0238ff7903c42884995
ingested-pages: ["[[DT-027-place]]", "[[DT-028-focus]]", "[[FR-133-show-a-plain-tree-with-captioned-arcs]]", "[[FR-134-choose-view-depth-and-order-in-one-header]]", "[[FR-135-isolate-the-arcs-of-a-selection]]", "[[FR-136-step-through-search-matches-without-selecting-them]]", "[[FR-137-assign-code-to-a-group-from-the-details]]", "[[FR-138-read-the-viewer-on-a-phone]]", "[[FR-139-use-the-viewer-with-the-keyboard-and-a-screen-reader]]", "[[FR-140-switch-the-viewer-between-rules-and-cycles]]", "[[FR-141-label-the-arcs-and-rows-that-break-rules]]", "[[FR-142-work-through-the-broken-rules-in-the-panel]]", "[[FR-143-show-accepted-violations-apart-from-new-ones]]", "[[FR-144-order-the-groups-as-in-the-rules]]", "[[FR-014-roll-up-dependencies-of-collapsed-rows]]", "[[FR-015-levelize-and-sort-siblings]]", "[[FR-016-highlight-cycles]]", "[[FR-017-show-details-and-jump-to-references]]", "[[FR-018-find-elements-by-name]]", "[[FR-022-create-views-and-nested-groups]]", "[[FR-023-assign-code-to-groups]]", "[[FR-039-accept-existing-violations-in-a-baseline]]", "[[FR-042-mark-arcs-that-violate-a-rule]]", "[[FR-068-show-the-kind-and-language-of-every-row]]", "[[FR-094-guide-first-time-users-in-the-viewer]]", "[[DT-004-arc]]", "[[DT-007-levelization]]", "[[DT-008-cycle]]", "[[DT-016-violation]]", "[[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]", "[[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]]", "[[RDM-019-m12-viewer-redesign]]", "[[FR-132-group-types-independently-in-the-viewer]]", "[[RDM-003-m7-more-languages]]", "[[RDM-004-m8-explore-and-share]]", "[[RDM-005-m9-build-and-speed]]", "[[RDM-015-m9-scan-speed-and-the-cache]]", "[[RDM-016-m10-answers-at-a-glance]]", "[[RDM-017-m11-structure-over-time]]"]
---

# Chat: Redesign of the viewer

The maintainer's request for a new design of the viewer, with 30 decisions, criteria and three delivery steps.

## Closing round
1. Step 2 is delivered before step 3, but the source's criteria need step 3. May step 2 be tested without the rule `no-pkg-cycles`, with the full picture in [[FR-144-order-the-groups-as-in-the-rules]]? → Yes (recommended option).
2. One PR per step or per requirement? → One per requirement. The release still ships them together (recommended option). This replaces "Each step is a PR of its own" in the source.
3. Do the orders A–Z and Lines stay, which the source does not name? → Yes (recommended option).
4. Does the new panel still say whether a violation is exact or by name? → Yes, in the details of a violation (recommended option).
5. Priority of FR-133 to FR-144? → `Should` for all (recommended option).
6. How does the redesign get its own release right after m6, when release keys stay the same? → It becomes m12, ships before m7 with the planned tag `v0.6.0`, and no release is renamed. The planned tags of m7 to m11 move up by one minor version (recommended option).

## Decisions in the opening round
- What does the focus Rules say after a user regroups code in the viewer? → It keeps the scan's result and says that the groups changed since the scan (recommended option).
- Does changing the order change which places of a cycle count as broken? → No. The order the focus starts with decides (recommended option). This refines decision 9 of the source.
- What is a place when one file holds types from different groups? → Still a pair of files. A file can form a place with itself, and a place that starts in two groups counts in both rows (recommended option).
- Does FR-132 belong to the redesign's release? → Yes, delivered before step 2 (recommended option).
