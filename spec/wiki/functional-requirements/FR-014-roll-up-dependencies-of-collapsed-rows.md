---
id: FR-014
type: functional-requirement
title: Roll up dependencies of collapsed rows
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-010-viewer-reference]]", "[[SRC-015-spec-viewer-arc-geometry]]", "[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-013-explore-the-dependency-structure]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Must
lane: backbone
order: 1
goal: []
delivery: implemented
delivery-checked: "2026-11-28T08:27:38Z"
---

# Roll up dependencies of collapsed rows

## Rationale

The same code must be readable at package, file, type or member level.

## Requirement

Arcs connect the visible rows. A collapsed row carries the dependencies of everything inside it. Downward arcs are drawn on the left, upward on the right, thicker for more references, and never over the labels ([[QR-002-arcs-never-cover-the-labels]]). *Show: Packages · Files · Types · Members* expands the whole tree to that level. [[FR-133-show-a-plain-tree-with-captioned-arcs]] changes the colours of the arcs and [[FR-134-choose-view-depth-and-order-in-one-header]] adds the depth Groups.

## Acceptance criteria

- [ ] Collapsing `com.example.domain` draws one arc from it for all dependencies of its classes on `service`.

## Hierarchy

- **Parent:** [[FR-013-explore-the-dependency-structure]]
- **Children:** none.
