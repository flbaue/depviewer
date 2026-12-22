---
id: FR-015
type: functional-requirement
title: Levelize and sort siblings
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-010-viewer-reference]]", "[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-013-explore-the-dependency-structure]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Must
lane: backbone
order: 2
goal: []
delivery: implemented
delivery-checked: "2026-12-22T19:30:00Z"
---

# Levelize and sort siblings

## Rationale

The order of rows is how a reader sees the layering of the code.

## Requirement

*Levelize* (default) orders siblings so that each depends only on siblings below it, with separator lines between levels and siblings in a cycle on one level. *A–Z*, *Lines* and *Elements* are the other orders. [[FR-134-choose-view-depth-and-order-in-one-header]] moves the orders into the menu "Show", and [[FR-144-order-the-groups-as-in-the-rules]] adds one.

## Acceptance criteria

- [ ] The packages of the fixture's `domain`/`service` cycle share one level.

## Hierarchy

- **Parent:** [[FR-013-explore-the-dependency-structure]]
- **Children:** none.
