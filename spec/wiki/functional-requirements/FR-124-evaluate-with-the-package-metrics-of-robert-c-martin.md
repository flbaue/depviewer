---
id: FR-124
type: functional-requirement
title: Evaluate with the package metrics of Robert C. Martin
status: draft
created: 2026-12-14
updated: 2026-12-14
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 6
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Evaluate with the package metrics of Robert C. Martin

## Rationale

Robert C. Martin's package metrics show which parts many others lean on and whether those parts are abstract enough to stay stable. Coupling per group was first part of [[FR-058-compute-structure-metrics-and-trends]] and moved here, counted as Martin counts it ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

`depviewer evaluate martin` gives per innermost group of a view and per module:

- **Afferent coupling (Ca):** the types outside it that depend on a type inside it.
- **Efferent coupling (Ce):** the types inside it that depend on a type outside it, externals left out.
- **Instability:** Ce / (Ca + Ce), "–" for 0 of 0.
- **Abstractness:** its interfaces and abstract classes divided by its types. The model does not record abstract classes yet, so this requirement adds that to the model ([[CC-001-the-model-as-the-contract-between-scanner-and-viewer]]).
- **Distance from the main sequence:** |abstractness + instability − 1|.
- **Stable dependencies:** each dependency from a group to a less stable group, the breaches of the Stable Dependencies Principle.

The viewer shows these per group and module through [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]].

It gives one block per view, with a row per innermost group, and one block for the modules. It is an evaluation model of [[FR-123-evaluate-the-architecture-with-an-evaluation-model]] and takes its options, output and exit codes. It gives values only, no score.

## Acceptance criteria

- [ ] Not defined yet: they are written when the maintainer schedules this requirement, with fixture numbers as [[FR-122-evaluate-with-the-modularity-maturity-index]] has them.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
