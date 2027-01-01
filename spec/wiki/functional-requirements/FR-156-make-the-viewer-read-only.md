---
id: FR-156
type: functional-requirement
title: Make the viewer read-only
status: draft
created: 2026-12-23
updated: 2027-01-01
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-013-explore-the-dependency-structure]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order:
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery: implemented
delivery-checked: "2027-01-01T06:16:39+00:00"
---

# Make the viewer read-only

## Rationale

The viewer file answers questions about one scan. Editing in it leaves changes in one browser, where they compete with the architecture file.

## Requirement

The viewer a scan writes shows and never edits. It serves four use cases: understand a code base, explain it to others, investigate a failed check and judge what a change touches.

- **It keeps** the tree, arcs, depth, search, details, references, the choice of a view, cycles, violations, *Open…* ([[FR-020-open-a-model-in-the-viewer]]) and its use on a phone and with the keyboard.
- **It gains** a list of all rules of the view with their number of violations, also those nobody breaks.
- **It loses** creating, changing and assigning groups and views, patterns, and the import and export of views. These are in [[DT-032-edit-mode]] only.
- **Browser storage** holds no views. Today it holds only that the guide was closed ([[FR-094-guide-first-time-users-in-the-viewer]]), later also the project folder of [[FR-092-open-a-reference-in-the-ide]]. Views stored earlier are ignored. The guide names `depviewer edit`.

It ships in the same release as [[FR-149-shape-the-architecture-in-edit-mode]], not before, because grouping would otherwise need JSON. The PR and the release notes say that views saved in browsers are gone ([[CON-006-persisted-view-keys-keep-their-meaning]]). The PR that builds it deprecates [[FR-024-share-views-as-a-file]], [[FR-043-keep-rules-and-patterns-on-export]] and [[FR-107-carry-saved-views-over-to-the-renamed-android-module]], and updates the pages that describe editing in the viewer, among them [[FR-021-draw-the-architecture-as-views-and-groups]], [[FR-022-create-views-and-nested-groups]], [[FR-023-assign-code-to-groups]], [[FR-041-show-pattern-assignments-as-by-pattern]], [[FR-087-edit-patterns-in-the-viewer]], [[FR-132-group-types-independently-in-the-viewer]], [[FR-137-assign-code-to-a-group-from-the-details]], [[CON-004-the-architecture-file-is-json-and-a-superset-of-the-views-format]], [[CON-005-selectors-are-resolved-only-in-the-scanner-core]], [[CC-003-persisted-view-keys]], [[CC-008-themes-and-browser-storage-in-the-viewer]], [[DT-009-view]], [[DT-012-persisted-view-key]], [[DT-014-architecture-file]], [[BB-013-viewer]], [[DN-005-web-browser]] and [[RS-004-draw-groups-in-the-viewer-and-share-them]].

## Acceptance criteria

- [ ] The viewer of the fixture offers no control that creates, renames, moves, assigns, imports or exports, and dragging a row changes nothing.
- [ ] With a view in browser storage from `v0.6.0`, the viewer shows only the views of the file.
- [ ] With `test/fixture-architecture.json`, the list names every rule of the view, those without a violation with 0.
- [ ] The guide names `depviewer edit`.

## Hierarchy

- **Parent:** [[FR-013-explore-the-dependency-structure]]
- **Children:** none.
