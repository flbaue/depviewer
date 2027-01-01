---
id: FR-094
type: functional-requirement
title: "Guide first-time users in the viewer"
status: review
created: 2026-12-06
updated: 2027-01-01
sources: ["[[SRC-050-chat-strategic-product-review]]", "[[SRC-066-chat-redesign-of-the-viewer]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-088-explore-and-share-the-picture-beyond-the-tree]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Could
lane: backbone
order: 6
goal: []
delivery: implemented
delivery-checked: "2027-01-01T06:19:24+00:00"
---

# Guide first-time users in the viewer

## Rationale

A new user opens a tree with arcs and no hint how to read it or how to set the architecture.

## Requirement

When no view exists, the viewer shows a short guide: how to read the arcs, how to look closer and, since [[FR-156-make-the-viewer-read-only]], how to set the architecture with `depviewer edit`. In [[DT-032-edit-mode]] it says how to create the first group. It stands above the legend in the details panel, so that it covers no code. The user can close it. The browser remembers that for the viewers of all projects ([[CC-008-themes-and-browser-storage-in-the-viewer]]). [[FR-133-show-a-plain-tree-with-captioned-arcs]] removes the legend, changes the colours and folds the help below the guide. [[FR-134-choose-view-depth-and-order-in-one-header]] renames *+ Group* to **New group**.

## Acceptance criteria

- [ ] The guide shows in a fixture viewer built without an architecture file and not in one built with `test/fixture-views.json`.
- [ ] After the user closes it, the guide stays closed when the page reloads and in the viewer of another project.
- [ ] In edit mode **New group** ends the guide.

## Hierarchy

- **Parent:** [[FR-088-explore-and-share-the-picture-beyond-the-tree]]
- **Children:** none.
