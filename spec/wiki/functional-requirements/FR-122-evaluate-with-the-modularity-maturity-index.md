---
id: FR-122
type: functional-requirement
title: Evaluate with the Modularity Maturity Index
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
order: 5
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Evaluate with the Modularity Maturity Index

## Rationale

Carola Lilienthal's Modularity Maturity Index rates how well a code base keeps its modules apart. Its measurable criteria give a team one short picture of where the structure stands, and depviewer can measure most of them from the scan ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

`depviewer evaluate mmi` ([[FR-123-evaluate-the-architecture-with-an-evaluation-model]]) gives per view the values of the measurable criteria, grouped as the Modularity Maturity Index groups them ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]):

- **Modularity**
  - **Code in modules:** the lines (`loc`) of the project's files whose top-level elements are all in a group of the view, divided by the lines of all the project's files.
  - **Size balance** of modules, innermost groups of the view, packages and files, in the lines of their own files: the median (the mean of the two middle values for an even count), the largest and the largest divided by the median. A group counts the files of its subgroups, a package not those of its subpackages, and only elements that hold files count.
- **Hierarchy**
  - **Cycles** at four levels: between the innermost groups of the view, between packages, between files and between types, nested types included. Each level gives the number of cycles, the largest cycle and the share of elements in a cycle. A group depends on another when one of its elements does. Ungrouped code is no group. The other levels find cycles as `no-cycles` finds them.
  - **Violation share:** the pairs of types with a dependency that `check` reports as a violation, divided by all pairs of types with a dependency. A pair goes from a type of the project to another type of the project or to an external type and counts once, however many dependencies it has. A member belongs to its innermost type, and code outside any type to its file, which then stands in for a type. Dependencies inside one type do not count. The violations are those of rules on dependencies: `no-cycles`, which the cycles cover, and `no-growth`, which needs an earlier model, do not count.

It gives values only, with no score: the criteria's weights and thresholds are not part of it, and nor are the criteria that need a person's judgment, such as pattern consistency.

> [!assumption] The criteria and their grouping into modularity and hierarchy are the agent's recollection of the Modularity Maturity Index. Its sources could not be read when this page was written, so check them against Carola Lilienthal's book before building. That a file's lines count as in a group when all its top-level elements are in one, and the violation share on pairs of types, are the agent's proposals.

## Acceptance criteria

- [ ] On the fixture with its architecture file, `evaluate mmi` gives the view `layers` code in modules of 138 of 204 lines: the 66 lines of `com.example.notify` are in no group.
- [ ] It gives the size balance of the innermost groups as median 32.5, largest 56 (`dom`) and ratio 1.72, of the packages as median 32.5, largest 66 and ratio 2.03, and of the files as median 19.5, largest 40 and ratio 2.05.
- [ ] It gives one cycle between groups, of `svc` and `dom`, 2 of 4 innermost groups in a cycle, one package cycle of 2 of the 6 packages that hold files, and no cycle of files or types.
- [ ] It gives the violation share as 1 of 51 pairs of types: `Order` → `PriceCalculator` breaks `layering` and `domain-pure` and counts once. With `--tests` it is 1 of 59.
- [ ] After `OrderService.place` starts to call `InMemoryOrderRepository.save`, `--before <model of the unchanged fixture>` shows the group cycle grow from 2 to 3 groups (`svc`, `dom`, `infra`), the package cycle from 2 to 3 packages, and the violation share from 1 of 51 to 2 of 52.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
