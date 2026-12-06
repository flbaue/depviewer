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
notation: prose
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

depviewer compares two models and shows added and removed dependencies and violations: `depviewer diff <before> <after>` as text or JSON, and the viewer colours added and removed arcs.

## Acceptance criteria

- [ ] On the fixture, the diff of the models before and after `OrderService.place` starts to call `InMemoryOrderRepository.save` lists that dependency as added and nothing else.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.

> [!note] Open points
> Whether `--since <git ref>` scans the other side itself is open.
