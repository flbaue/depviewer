---
id: FR-059
type: functional-requirement
title: Diff two scans or branches
status: draft
created: 2026-11-27
updated: 2026-12-06
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: []
priority: Could
release: unscheduled
lane: backbone
order: 2
goal: []
delivery:
delivery-checked:
---

# Diff two scans or branches

## Rationale

Reviewers want to see what structure a branch changes.

## Requirement

depviewer compares two models and shows added and removed dependencies and violations: `depviewer diff <before> <after>`, and the viewer colours added and removed arcs.

## Acceptance criteria

- [ ] On the fixture, after `OrderService.place` starts to call `InMemoryOrderRepository.save`, the diff lists the `call`, `new` and `uses` dependencies at `OrderService.java:21`, the `layering` violation and the grown `no-pkg-cycles` cycle as added, and the former cycle as removed.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.

> [!note] Open points
> Open: whether a dependency whose line only moved counts as changed, and whether `--since <git ref>` scans the other side itself.
