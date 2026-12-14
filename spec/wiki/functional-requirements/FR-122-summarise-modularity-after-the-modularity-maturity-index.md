---
id: FR-122
type: functional-requirement
title: Summarise modularity after the Modularity Maturity Index
status: draft
created: 2026-12-14
updated: 2026-12-14
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: ["[[FR-058-compute-structure-metrics-and-trends]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 5
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Summarise modularity after the Modularity Maturity Index

## Rationale

Carola Lilienthal's Modularity Maturity Index rates how well a code base keeps its modules apart, and its measurable criteria give a team one short picture of where the structure stands. depviewer can measure most of them from the scan ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

`depviewer metrics --summary` prints a short block per view before the other metrics, or alone, with the values of the measurable criteria, grouped as the Modularity Maturity Index groups them ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]):

- **Modularity**
  - **Code in modules:** the lines of the project's files whose top-level elements are all in a group of the view, divided by the lines of all the project's files.
  - **Size balance** of modules, innermost groups of the view, packages and files, in the lines (`loc`) of their own files: the median (the mean of the two middle values for an even count), the largest and the largest divided by the median. A group counts the files of its subgroups, a package not those of its subpackages, and only elements that hold files count.
- **Hierarchy**
  - **Cycles:** the share of elements in cycles and the largest cycle, per level, as [[FR-058-compute-structure-metrics-and-trends]] computes them.
  - **Violation share** of the view, as FR-058 computes it.

It shows values only, with no score: the criteria's weights and thresholds are not part of it. The judgment criteria of the index, such as pattern consistency, are not either. With `--before <model>` each value shows its earlier value and the change. It takes the options of `metrics`, leaves test code out unless `--tests`, prints text or versioned JSON with `--format json`, and exits 0, or 2 on misuse.

> [!assumption] The criteria and their grouping into modularity and hierarchy are the agent's recollection of the Modularity Maturity Index. Its sources could not be read when this page was written, so check them against Carola Lilienthal's book before building. A file's lines count as in a group when all its top-level elements are in one, which is the agent's proposal.

## Acceptance criteria

- [ ] On the fixture with its architecture file, `metrics --summary` gives the view `layers` code in modules of 138 of 204 lines: the 66 lines of `com.example.notify` are in no group.
- [ ] It gives the size balance of the innermost groups as median 32.5, largest 56 (`dom`) and ratio 1.72, of the packages as median 32.5, largest 66 and ratio 2.03, and of the files as median 19.5, largest 40 and ratio 2.05.
- [ ] Its cycle and violation values equal those of `metrics` without `--summary`.
- [ ] With `--tests`, code in modules is 152 of 232 lines.
- [ ] After `OrderService.place` starts to call `InMemoryOrderRepository.save`, `--before <model of the unchanged fixture>` shows the violation share and the package cycle with their change, as `metrics --before` does.
- [ ] `--format json` holds the same values as the text, grouped in the same way.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
