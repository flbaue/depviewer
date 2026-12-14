---
id: FR-058
type: functional-requirement
title: Compute structure metrics and trends
status: draft
created: 2026-11-27
updated: 2026-12-14
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Could
lane: backbone
order: 1
goal: []
delivery:
delivery-checked:
---

# Compute structure metrics and trends

## Rationale

Numbers make erosion visible between reviews.

## Requirement

`depviewer metrics [<project-dir>]` computes, from a scan or from `--model <file>`, these metrics ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]):

- **Coupling** of each module and each package: Ca, the number of other modules or packages of the project that depend on it, Ce, the number of them it depends on, and the instability Ce / (Ca + Ce), 0 when both are 0. External packages do not count.
- **Cycles** at each level `query cycles` knows (package, file and type): how many there are, how many elements the largest one holds, and the share of the elements of that level that sit in any cycle, as `query cycles` finds them.
- **Violations** of each view of the architecture file, with `--rules <file>` as `check` reads it: the share of the project's dependencies that break at least one rule.
- **Size balance** of modules, packages and files, in the lines of code of their files: the median, the largest and the largest divided by the median.

With `--before <model>` it also shows each metric of the earlier model and the change. Nothing is stored between scans: the earlier model is a file, for example the model of `main` that CI keeps. It prints text, or versioned JSON with `--format json`, as `check` does. The viewer shows the coupling of each module and package row and the cycle counts. A scan with `--before <model>` writes the earlier model's metrics into the viewer too, which then shows each change. The core computes the numbers once for both ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

The cycles, the violations and the size balance follow the Modularity Maturity Index of Carola Lilienthal ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]). ACD, NCCD and the violations per rule ([[FR-115-summarise-the-violations-by-rule]]) are not part of it.

## Acceptance criteria

- [ ] On the fixture, `depviewer metrics --model <model>` prints Ca, Ce and instability for every module and package, and each Ca and Ce equals the number of distinct other modules or packages `query dependents` and `query dependencies` name at that level, external packages left out: 1 for `com.example.service`. Test code counts as it does for `query`, unless `--no-tests`.
- [ ] On the fixture, the cycle counts at package, file and type level equal the cycles `query cycles --level <level>` lists, the largest size is the number of elements of its longest cycle, and the package share is 2 divided by the number of the fixture's packages.
- [ ] With the fixture's architecture file, the share of violating dependencies equals the dependencies `check` reports, counted once each, divided by all dependencies of the project's code.
- [ ] The size balance of the fixture's packages names the median and the largest of the summed `loc` of their files, and their ratio.
- [ ] After `OrderService.place` starts to call `InMemoryOrderRepository.save`, `metrics --before <model of the unchanged fixture>` shows the higher Ce of the package of `OrderService`, the grown package cycle and each change as before, now and difference.
- [ ] `--format json` writes a versioned report that holds the same numbers as the text.
- [ ] In the viewer of the fixture, each module and package row shows its Ca, Ce and instability, with the same numbers as the command line. With `--before`, the rows show the change too.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.

> [!assumption] The command line `depviewer metrics [<project-dir>]` with `--model <file>` and `--rules <file>`, an instability of 0 when Ca and Ce are both 0, the share of violating dependencies counted per dependency, and the size balance as the largest over the median are the agent's proposal. The source names the measures, not these details.
