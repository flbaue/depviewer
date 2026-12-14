---
id: FR-126
type: functional-requirement
title: Evaluate with the component measures of the SIG maintainability model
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
order: 8
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Evaluate with the component measures of the SIG maintainability model

## Rationale

The maintainability model of the Software Improvement Group (SIG), which follows ISO 25010, judges how a system splits into components. Its component measures fit depviewer, which knows the components as groups ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

`depviewer evaluate sig` gives per view, with the innermost groups as components:

- **Component balance:** the number of components and how evenly the code spreads over them.
- **Component independence:** the share of code that no other component depends on.

It gives values only, without SIG's star ratings, whose benchmark thresholds are not public in full.

> [!assumption] The definitions are the agent's recollection of the SIG model. Check them against SIG's published guidance before building.

It gives one block per view. It is an evaluation model of [[FR-123-evaluate-the-architecture-with-an-evaluation-model]] and takes its options, output and exit codes. It gives values only, no score.

## Acceptance criteria

- [ ] Not defined yet: they are written when the maintainer schedules this requirement, with fixture numbers as [[FR-122-evaluate-with-the-modularity-maturity-index]] has them.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
