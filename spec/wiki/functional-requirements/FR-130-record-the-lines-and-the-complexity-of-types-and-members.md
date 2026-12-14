---
id: FR-130
type: functional-requirement
title: Record the lines and the complexity of types and members
status: draft
created: 2026-12-14
updated: 2026-12-14
sources: ["[[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 12
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Record the lines and the complexity of types and members

## Rationale

Three criteria of the Modularity Maturity Index need the size of types and methods and the cyclomatic complexity of methods, and the model holds lines only for files ([[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]).

## Requirement

The model gives every type and every member a `loc`, the lines from the start of its declaration to its end, and every method and constructor a `cc`, its cyclomatic complexity: one plus its decision points. Every extractor delivers them, and the model's version says that it holds them ([[CC-001-the-model-as-the-contract-between-scanner-and-viewer]]). An extractor that cannot compute them leaves them out, and [[FR-122-evaluate-with-the-modularity-maturity-index]] then has no value for criteria 1.3.1, 1.3.2 and 1.3.4.

## Acceptance criteria

- [ ] Not defined yet: they are written when the maintainer schedules this requirement.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.

> [!note] Open points
> Open: which decision points count in each language, such as `&&`, `?:` and `case`.
