---
id: RDM-019
type: roadmap-entry
title: "m12: viewer redesign"
status: draft
created: 2026-12-22
updated: 2026-12-23
sources: ["[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [roadmap-entry]
kind: "release"
release-key: "m12-viewer-redesign"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-139-use-the-viewer-with-the-keyboard-and-a-screen-reader]]"}, {"to": "[[FR-133-show-a-plain-tree-with-captioned-arcs]]"}, {"to": "[[FR-134-choose-view-depth-and-order-in-one-header]]"}, {"to": "[[FR-135-isolate-the-arcs-of-a-selection]]"}, {"to": "[[FR-136-step-through-search-matches-without-selecting-them]]"}, {"to": "[[FR-137-assign-code-to-a-group-from-the-details]]"}, {"to": "[[FR-138-read-the-viewer-on-a-phone]]"}, {"to": "[[FR-132-group-types-independently-in-the-viewer]]"}, {"to": "[[FR-140-switch-the-viewer-between-rules-and-cycles]]"}, {"to": "[[FR-141-label-the-arcs-and-rows-that-break-rules]]"}, {"to": "[[FR-142-work-through-the-broken-rules-in-the-panel]]"}, {"to": "[[FR-143-show-accepted-violations-apart-from-new-ones]]"}, {"to": "[[FR-144-order-the-groups-as-in-the-rules]]"}, {"to": "[[FR-087-edit-patterns-in-the-viewer]]"}]
uses: []
---

# m12: viewer redesign

**Deliverable.** The viewer gets a new design: it opens with the broken rules, isolates what a user selects, works on narrow windows and phones, meets WCAG 2.1 AA, and edits the patterns of an architecture file. It shipped after m6 and before [[RDM-003-m7-more-languages]], although its number is higher: the keys of the planned releases stay ([[SRC-066-chat-redesign-of-the-viewer]]). The maintainer released it as `v0.6.0` on 2026-12-23.

**Order.** Each requirement is a PR of its own. [[ISS-058-the-group-button-saves-an-event-as-the-group-s-parent]] is fixed first.

1. Look and accessibility: [[FR-139-use-the-viewer-with-the-keyboard-and-a-screen-reader]] first, because the others build on its keyboard control, then [[FR-133-show-a-plain-tree-with-captioned-arcs]] to [[FR-138-read-the-viewer-on-a-phone]].
2. Focus: [[FR-132-group-types-independently-in-the-viewer]], then [[FR-140-switch-the-viewer-between-rules-and-cycles]] to [[FR-143-show-accepted-violations-apart-from-new-ones]].
3. Order: [[FR-144-order-the-groups-as-in-the-rules]].
4. Editing: [[FR-087-edit-patterns-in-the-viewer]]. The maintainer moved it here from [[RDM-002-m6-easy-start]] on 2026-12-22 and decided its open points on 2026-12-23 ([[SRC-069-chat-edit-patterns-in-the-viewer]]).

**Still open after the release.** This check was planned before the release: the maintainer reaches the reference `Order.java:25` ([[FR-139-use-the-viewer-with-the-keyboard-and-a-screen-reader]]) and assigns `com.example.notify` to a new group and then to Service ([[FR-137-assign-code-to-a-group-from-the-details]]) with VoiceOver.
