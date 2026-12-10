---
id: FR-089
type: functional-requirement
title: "Show an overview of the whole structure"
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
order: 1
goal: []
delivery:
delivery-checked:
---

# Show an overview of the whole structure

## Rationale

In a large project the cycles are hidden until the tree is expanded.

## Requirement

The viewer shows an overview of the whole structure, such as a dependency matrix (DSM) or a mini-map, with cycles marked.

## Acceptance criteria

- [ ] On the fixture at package level, the overview marks the cycle of `com.example.domain` and `com.example.service`.

## Hierarchy

- **Parent:** [[FR-088-explore-and-share-the-picture-beyond-the-tree]]
- **Children:** none.
