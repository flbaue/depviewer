---
id: FR-059
type: functional-requirement
title: Diff two scans or branches
status: draft
created: 2026-11-27
updated: 2026-12-14
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-050-chat-strategic-product-review]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: ["[[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Could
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

depviewer compares two models and shows added and removed dependencies and violations: `depviewer diff <before> <after>`, and the viewer colours added and removed arcs. The viewer gets the earlier side from a scan with `--before <model>`, which writes the added and removed dependencies into it, so the core computes them once for both. A removed dependency is drawn only when both its elements still exist. The viewer lists the others in a panel ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]). `depviewer diff` takes two model files and runs no Git: whoever runs it scans each side. Two dependencies are the same when they join the same two elements with the same kind, whatever their line, as `check --before` matches them ([[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]). It prints text, or versioned JSON with `--format json` ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Acceptance criteria

- [ ] On the fixture, after `OrderService.place` starts to call `InMemoryOrderRepository.save`, the diff lists the `call`, `new` and `uses` dependencies at `OrderService.java:21`, the `layering` violation and the grown `no-pkg-cycles` cycle as added, and the former cycle as removed.
- [ ] A scan of the changed fixture with `--before <model of the unchanged fixture>` writes a viewer that colours the arcs at `OrderService.java:21` as added.
- [ ] A scan of the unchanged fixture with `--before <model of the changed fixture>` writes a viewer that colours the arcs at `OrderService.java:21` as removed.
- [ ] With `--before` an earlier model that also holds a class `Extra` in `com.example.app` with a dependency on `Order`, the viewer lists that removed dependency in its panel and draws no arc for it.
- [ ] A dependency that only moved to another line is neither added nor removed.
- [ ] `--format json` writes a versioned report with the same added and removed items as the text.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.

> [!note] Open points
> Open: whether the MCP server gets a `diff` tool, for [[GOAL-004-one-answer-in-every-interface]].
