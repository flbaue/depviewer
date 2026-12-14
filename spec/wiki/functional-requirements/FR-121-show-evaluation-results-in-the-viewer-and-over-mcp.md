---
id: FR-121
type: functional-requirement
title: Show evaluation results in the viewer and over MCP
status: draft
created: 2026-12-14
updated: 2026-12-14
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]", "[[BB-015-mcp-server]]"]
priority: Could
lane: backbone
order: 13
goal: []
delivery:
delivery-checked:
---

# Show evaluation results in the viewer and over MCP

## Rationale

The values of an evaluation model help most while a user draws groups in the viewer, and agents want them as one tool call. The maintainer deferred both, so that m11 stays small ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

- **The viewer shows the measures of an evaluation model** next to its rows, per group, module, package and file, such as the coupling of [[FR-124-evaluate-with-the-package-metrics-of-robert-c-martin]]. It computes them from the current grouping, so they stay right while the user edits a view, and `scripts/check.sh` checks that the viewer and `depviewer evaluate` give the same values on the fixture.
- **A panel in the viewer** lists the removed dependencies whose elements no longer exist, which [[FR-059-diff-two-scans-or-branches]] cannot draw as arcs.
- **An MCP tool `evaluate`** wraps [[FR-123-evaluate-the-architecture-with-an-evaluation-model]].

## Acceptance criteria

- [ ] Not defined yet: they are written when the maintainer schedules this requirement.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.

> [!note] Open points
> Open: which of the three parts to build, and on which release.
