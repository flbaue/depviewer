---
id: FR-129
type: functional-requirement
title: Evaluate change coupling and hotspots from the Git history
status: draft
created: 2026-12-14
updated: 2026-12-14
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]", "[[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 11
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Evaluate change coupling and hotspots from the Git history

## Rationale

Adam Tornhill shows that the history of a code base reveals coupling and risk that the code alone does not: files that always change together, and large files that change often. The maintainer wants the Git history used where it fits ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

`depviewer evaluate history` reads the Git history of the project folder and gives:

- **Change coupling:** pairs of files that change in the same commits, with the number of shared commits and their share of each file's commits. A pair in different groups without a dependency between them shows coupling the scan cannot see.
- **Hotspots:** files ranked by their number of commits times their lines.

It reads the history only and must run no code of the project. How far back it reads is an option.

> [!note] Open points
> Open: depviewer needs no tool but the scanned language's toolchain today, and this needs Git on the `PATH`, or a reader of the history built in. Also open: how the history follows renamed files, and how it keeps the scanned repository's own Git settings, such as `core.fsmonitor` or a diff driver, from running code ([[CON-014-a-scan-runs-no-code-of-the-scanned-project]]).

It gives one block for the whole project. It is an evaluation model of [[FR-123-evaluate-the-architecture-with-an-evaluation-model]] and takes its options, output and exit codes. It gives values only, no score.

## Acceptance criteria

- [ ] Not defined yet: they are written when the maintainer schedules this requirement, with fixture numbers as [[FR-122-evaluate-with-the-modularity-maturity-index]] has them.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
