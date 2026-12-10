---
id: FR-093
type: functional-requirement
title: "Try moving an element and see the effect"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-088-explore-and-share-the-picture-beyond-the-tree]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Could
release: m8-explore-and-share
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

The viewer moves a file or type to another package without changing code, and shows the arcs, levels and cycles as they would be.

## Acceptance criteria

- [ ] Moving `PriceCalculator` into `com.example.domain` in the fixture removes the cycle of domain and service from the picture.

## Hierarchy

- **Parent:** [[FR-088-explore-and-share-the-picture-beyond-the-tree]]
- **Children:** none.

> [!note] Open points
> The viewer does not resolve patterns ([[CON-005-selectors-are-resolved-only-in-the-scanner-core]]), so a moved element keeps the group its old place gave it.
