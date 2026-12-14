---
id: FR-057
type: functional-requirement
title: Measure and compare structure over time
status: review
created: 2026-11-27
updated: 2026-12-14
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: feature
parent: []
building-blocks: []
priority: Could
lane: backbone
order: 11
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Measure and compare structure over time

## Rationale

Erosion is easier to stop when it shows as a trend.

## Requirement

A diff of two scans or branches, and in `check` a limit on the size of cycles and a warning on new dependencies between groups. The structure is measured through evaluation models: `depviewer evaluate <name>` measures it as one school of architecture evaluation does, with the change against an earlier scan ([[FR-123-evaluate-the-architecture-with-an-evaluation-model]]). The first evaluation model is Carola Lilienthal's Modularity Maturity Index ([[FR-122-evaluate-with-the-modularity-maturity-index]]). The package metrics of Robert C. Martin, the levelization metrics of John Lakos, the component measures of the SIG maintainability model, propagation cost, the decoupling level, and change coupling and hotspots from the Git history follow as evaluation models of their own. The results in the viewer and the MCP tool are [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]], and the violations per rule are [[FR-115-summarise-the-violations-by-rule]]. The maintainer chose evaluation models over the single metrics of [[FR-058-compute-structure-metrics-and-trends]] ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Hierarchy

- **Parent:** none.
- **Children:** see `parent:` backlinks.
