---
id: FR-121
type: functional-requirement
title: Further structure metrics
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
order: 4
goal: []
delivery:
delivery-checked:
---

# Further structure metrics

## Rationale

The maintainer chose these with [[FR-058-compute-structure-metrics-and-trends]] and then deferred them, so that m11 stays small. They wait here until the maintainer schedules them ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

- **Size balance** of modules, packages and files, after the Modularity Maturity Index: the median size in lines, the largest and the largest divided by the median.
- **Metric columns in the viewer** for every package and file row, besides the groups and modules of [[FR-058-compute-structure-metrics-and-trends]].
- **A panel in the viewer** that lists removed dependencies whose elements no longer exist, which [[FR-059-diff-two-scans-or-branches]] cannot draw as arcs.
- **An MCP tool `metrics`** that wraps the command line.

## Acceptance criteria

- [ ] Not defined yet: they are written when the maintainer schedules this requirement.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.

> [!note] Open points
> Open: which of the four parts to build, and on which release. Until then this is the one requirement on no release. The design review noted that on packages and files one oversized element sets the size balance, so a share of lines in elements above a multiple of the median may serve better there.
