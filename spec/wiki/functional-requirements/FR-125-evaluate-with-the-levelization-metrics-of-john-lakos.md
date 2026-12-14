---
id: FR-125
type: functional-requirement
title: Evaluate with the levelization metrics of John Lakos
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
order: 7
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Evaluate with the levelization metrics of John Lakos

## Rationale

John Lakos measures how much of a system each part needs to be built and tested, which grows fast when parts depend on each other in cycles. depviewer already levelizes, so every number is in the scan ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

`depviewer evaluate lakos` gives at file level, and per package and per innermost group of a view:

- **Cumulative component dependency (CCD):** the sum, over all files, of the files each one depends on directly or indirectly, itself included.
- **Average component dependency (ACD):** CCD divided by the number of files.
- **Normalised CCD (NCCD):** CCD divided by the CCD of a balanced binary tree of as many files.
- **Relative cyclicity:** the square root of the sum of the squared sizes of the cycles, divided by the number of files, after Sonargraph.

> [!assumption] The formulas are the agent's recollection of Lakos's *Large-Scale C++ Software Design* and of Sonargraph's documentation. Check them before building.

It gives one block for the whole project, for files and packages, and one block per view, for its innermost groups. It is an evaluation model of [[FR-123-evaluate-the-architecture-with-an-evaluation-model]] and takes its options, output and exit codes. It gives values only, no score.

## Acceptance criteria

- [ ] Not defined yet: they are written when the maintainer schedules this requirement, with fixture numbers as [[FR-122-evaluate-with-the-modularity-maturity-index]] has them.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
