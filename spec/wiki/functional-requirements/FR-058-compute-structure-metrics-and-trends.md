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

`depviewer metrics [--model <file>] [--rules <file>] [--view <id>] [--before <model>] [--tests] [--format text|json] [<project-dir>...]` computes, from a scan or a model, these metrics ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]):

- **Coupling** of each group of the view and each module: Ca, the number of other groups or modules that depend on it, Ce, the number it depends on, and the instability Ce / (Ca + Ce), shown as "–" (`null` in JSON) when both are 0. For a group, the others are the innermost groups outside it, and a group stands for itself and its subgroups. Beside it, the number of dependencies between each pair of innermost groups, so that coupling growing from 10 to 300 references shows. Ungrouped code and external packages do not count.
- **Cycles** at package, file and type level, as `no-cycles` finds them: how many there are, how many elements the largest holds, and the share of the elements of that level in any cycle. At package level the elements are the packages that hold files, at file level the files, at type level the top-level types.
- **Violation share** of the view: the dependencies that break a rule between groups (`layers`, `forbid`, `allow-only`, `independent`), each counted once, divided by all dependencies from the project's code to the project's code. Cycles are not violations here, and dependencies on external packages count in neither number.

Group coupling and the violation share need `--rules`, read as `check` reads it. Test code is left out unless `--tests`, as the rules leave it out. With `--before <model>`, each metric shows its earlier value and the change. The earlier model is grouped and checked with the current architecture file, and an element on one side only counts on that side. When the `analysis` of the two models names other tools or extractor versions, `metrics` warns that some changes may come from the scanner. It prints text, or versioned JSON with `--format json`, and exits 0, or 2 on misuse ([[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]]).

The viewer shows the coupling of each group and module and the cycle counts. A scan with `--before <model>` writes the earlier values into the viewer too, which then shows each change, and the numbers follow the viewer's Tests toggle. The core computes the numbers once for both.

The cycle share and the violation share follow the Modularity Maturity Index of Carola Lilienthal, the coupling Robert C. Martin. Size balance, metric columns for every row, and an MCP tool are [[FR-121-further-structure-metrics]]. ACD, NCCD and the violations per rule ([[FR-115-summarise-the-violations-by-rule]]) are not part of this requirement.

## Acceptance criteria

- [ ] On the fixture with its architecture file, `metrics` gives `svc` Ca 2 (`app`, `dom`), Ce 1 (`dom`) and instability 0.33, `dom` Ca 3, Ce 1 and 0.25, `infra` Ca 1, Ce 1 and 0.5, `app` Ca 0, Ce 3 and 1, `core` Ca 2, Ce 0 and 0, and the module `fixture` "–".
- [ ] It counts 10 dependencies from `svc` to `dom` and 2 from `dom` to `svc`.
- [ ] It finds one package cycle of 2 packages, a package share of 2 of the 6 packages that hold files, and no file or type cycle.
- [ ] The violation share is 2 of 75: the two dependencies of `Order.total` on `com.example.service` break `layering`.
- [ ] After `OrderService.place` starts to call `InMemoryOrderRepository.save`, `metrics --before <model of the unchanged fixture>` shows `svc` Ce 1 → 2, 3 dependencies from `svc` to `infra`, the package cycle 2 → 3 packages and the violation share 2 → 5 of 75 → 78.
- [ ] With two models whose `analysis` names different extractor versions, `metrics --before` prints the warning.
- [ ] `--format json` holds the same numbers as the text, and instability "–" is `null`.
- [ ] In the viewer of the fixture the groups and the module show the same coupling as the command line, and with the Tests toggle on, the numbers of `metrics --tests`.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
