---
id: FR-016
type: functional-requirement
title: Highlight cycles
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
order: 3
goal: []
delivery: implemented
delivery-checked: "2026-12-22T19:30:00Z"
---

# Highlight cycles

## Rationale

Cycles are the most common sign of eroded structure.

## Requirement

Upward dependencies that close a [[DT-008-cycle]] are drawn red and every row in a cycle gets a red bar. Other upward dependencies are blue. [[FR-140-switch-the-viewer-between-rules-and-cycles]] limits this to the focus Cycles and replaces the red bar with a text.

## Acceptance criteria

- [ ] The `domain`/`service` cycle of the fixture shows red arcs and red bars on both packages.

## Hierarchy

- **Parent:** [[FR-013-explore-the-dependency-structure]]
- **Children:** none.
