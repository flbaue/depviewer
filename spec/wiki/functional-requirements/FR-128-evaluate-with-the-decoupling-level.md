---
id: FR-128
type: functional-requirement
title: Evaluate with the decoupling level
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
order: 10
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Evaluate with the decoupling level

## Rationale

Mo, Cai and Kazman's decoupling level measures how well a system splits into modules that can change independently, after its design rule hierarchy ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

`depviewer evaluate decoupling` gives per module the decoupling level of its files, a value from 0 to 1, computed from the design rule hierarchy of their dependencies.

> [!assumption] The measure is the agent's recollection of Mo, Cai and Kazman's paper of 2016. Check how it is computed before building.

It gives one block for the whole project, with a row per module. It is an evaluation model of [[FR-123-evaluate-the-architecture-with-an-evaluation-model]] and takes its options, output and exit codes. It gives values only, no score.

## Acceptance criteria

- [ ] Not defined yet: they are written when the maintainer schedules this requirement, with fixture numbers as [[FR-122-evaluate-with-the-modularity-maturity-index]] has them.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
