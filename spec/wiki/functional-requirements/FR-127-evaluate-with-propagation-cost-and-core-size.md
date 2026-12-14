---
id: FR-127
type: functional-requirement
title: Evaluate with propagation cost and core size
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
order: 9
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Evaluate with propagation cost and core size

## Rationale

MacCormack, Rusnak and Baldwin measure how far a change can spread through a system and how large its tangled core is. Both come from the dependencies alone ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

`depviewer evaluate propagation` gives per module and for the whole project, at file level:

- **Propagation cost:** the share of all pairs of files where the one reaches the other through dependencies, directly or indirectly.
- **Core size:** the files in the largest cycle, as a number and as a share of all files.
- **Core and periphery:** how many files are in the core, depend on it, are depended on by it, or neither.

> [!assumption] The definitions are the agent's recollection of MacCormack, Rusnak and Baldwin's papers. Check them before building.

It gives one block for the whole project, with a row per module. It is an evaluation model of [[FR-123-evaluate-the-architecture-with-an-evaluation-model]] and takes its options, output and exit codes. It gives values only, no score.

## Acceptance criteria

- [ ] Not defined yet: they are written when the maintainer schedules this requirement, with fixture numbers as [[FR-122-evaluate-with-the-modularity-maturity-index]] has them.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
