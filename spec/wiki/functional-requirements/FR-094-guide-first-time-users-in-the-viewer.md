---
id: FR-094
type: functional-requirement
title: "Guide first-time users in the viewer"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-088-explore-and-share-the-picture-beyond-the-tree]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Could
release: unscheduled
lane: backbone
order: 6
goal: []
delivery:
delivery-checked:
---

# Guide first-time users in the viewer

## Rationale

A new user opens a tree with arcs and no hint how to read it or how to draw a view.

## Requirement

When no view exists, the viewer shows a short guide: how to read the arcs and how to create the first group. The user can close it for good.

## Acceptance criteria

- [ ] The guide shows on the first open of a fixture viewer built without `--views`, and not after it was closed.

## Hierarchy

- **Parent:** [[FR-088-explore-and-share-the-picture-beyond-the-tree]]
- **Children:** none.
