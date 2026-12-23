---
id: FR-093
type: functional-requirement
title: "Try moving an element and see the effect"
status: draft
created: 2026-12-06
updated: 2026-12-23
sources: ["[[SRC-050-chat-strategic-product-review]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-088-explore-and-share-the-picture-beyond-the-tree]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Could
lane: backbone
order: 5
goal: []
delivery:
delivery-checked:
---

# Try moving an element and see the effect

## Rationale

Before a refactoring, a team wants to know whether moving a class breaks a cycle.

## Requirement

In [[DT-032-edit-mode]], a user moves a file or type to another package without changing code, and the app shows the arcs, levels and cycles as they would be.

The core resolves the patterns for the new place, so the moved element gets the group that place gives it.

## Acceptance criteria

- [ ] Moving `PriceCalculator` into `com.example.domain` in the fixture removes the cycle of domain and service from the picture.

## Hierarchy

- **Parent:** [[FR-088-explore-and-share-the-picture-beyond-the-tree]]
- **Children:** none.
