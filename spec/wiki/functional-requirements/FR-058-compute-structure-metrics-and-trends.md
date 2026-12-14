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
- **Cycles** at each level `query cycles` knows (package, file and type): how many there are, how many elements the largest one holds, and the share of the elements of that level that sit in any cycle, as `query cycles` finds them. At package level the elements are the packages that hold files, and external packages do not count.
- **Violations** of each view of the architecture file, with `--rules <file>` as `check` reads it: per view, the dependencies that at least one violation of the view's rules names, divided by all dependencies whose source is the project's code. Test code counts in both only where the rules include it.
- **Size balance** of modules, packages and files, in the lines (`loc`) of their own files, without those of subpackages, only for elements that hold files: the median (the mean of the two middle values for an even count), the largest and the largest divided by the median.

With `--before <model>` it also shows each metric of the earlier model and the change. Nothing is stored between scans: the earlier model is a file, for example the model of `main` that CI keeps. It prints text, or versioned JSON with `--format json`, as `check` does. The viewer shows the coupling of each module and package row and the cycle counts. The cycle share, the violation share and the size balance are on the command line. A scan with `--before <model>` writes the earlier model's metrics into the viewer too, which then shows each change. The core computes the numbers once for both ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

The cycle share, the violation share and the size balance follow the Modularity Maturity Index of Carola Lilienthal ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]). ACD, NCCD and the violations per rule ([[FR-115-summarise-the-violations-by-rule]]) are not part of this requirement.

> [!assumption] The command line `depviewer metrics [<project-dir>]` with `--model <file>` and `--rules <file>`, an instability of 0 when Ca and Ce are both 0, how the cycle share, the violation share and the size balance are counted, and that the last three stay on the command line are the agent's proposal. The source names the measures, not these details.

## Acceptance criteria

- [ ] On the fixture, `depviewer metrics --model <model>` prints Ca, Ce and instability for every module and package, and each Ca and Ce equals the number of distinct other modules or packages `query dependents` and `query dependencies` name at that level, external packages left out: 1 for `com.example.service`. Test code counts as it does for `query`, unless `--no-tests`.
- [ ] On the fixture, the cycle counts at package, file and type level equal the cycles `query cycles --level <level>` lists, the largest size is the number of elements of its longest cycle, and the package share is 2 of the 6 packages that hold files.
- [ ] With the fixture's architecture file, the violation share of each view equals the distinct dependencies the refs of `check --format json` name for that view, divided by the dependencies whose source is the fixture's main code.
- [ ] The size balance of the fixture's packages, test files included, is median 32.5, largest 80 and ratio 2.46, from the six packages that hold files (8, 17, 22, 43, 62 and 80 lines).
- [ ] After `OrderService.place` starts to call `InMemoryOrderRepository.save`, `metrics --before <model of the unchanged fixture>` shows the higher Ce of the package of `OrderService`, the grown package cycle and each change as before, now and difference.
- [ ] `--format json` writes a versioned report that holds the same numbers as the text.
- [ ] In the viewer of the fixture, each module and package row shows its Ca, Ce and instability, with the same numbers as the command line. With `--before`, the rows show the change too.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.

> [!note] Open points
> Open: whether the MCP server gets a `metrics` tool, for [[GOAL-004-one-answer-in-every-interface]].
