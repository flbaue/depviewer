---
id: FR-058
type: functional-requirement
title: Compute structure metrics and trends
status: deprecated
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

> [!warning] Deprecated on 2026-12-14: the maintainer replaced single metrics with evaluation models ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]). The command is [[FR-123-evaluate-the-architecture-with-an-evaluation-model]] with `--before`. The cycles and the violation share are part of [[FR-122-evaluate-with-the-modularity-maturity-index]], and the coupling per group and module part of [[FR-124-evaluate-with-the-package-metrics-of-robert-c-martin]]. The text below is kept as it was, with renamed links updated.

## Rationale

Numbers make erosion visible between reviews.

## Requirement

`depviewer metrics [--model <file>] [--rules <file>] [--view <id>] [--before <model>] [--tests] [--format text|json] [<project-dir>...]` computes, from a scan or a model, these metrics ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]):

- **Coupling** of each group of the view and each module: Ca, the number of other groups or modules that depend on it, Ce, the number it depends on, and the instability Ce / (Ca + Ce), shown as "–" (`null` in JSON) when both are 0. For a group, the others are the innermost groups outside it, and a group stands for itself and its subgroups. Beside it, the number of references between each pair of innermost groups, so that coupling growing from 10 to 300 references shows. Ungrouped code and external packages do not count.
- **Cycles** at package, file and type level, as `no-cycles` finds them: how many there are, how many elements the largest holds, and the share of the elements of that level in any cycle. At package level the elements are the packages that hold files, at file level the files, at type level the types, nested types included, as `no-cycles` counts them.
- **Violation share** of the view: the dependencies that break a rule between groups (`layers`, `forbid`, `allow-only`, `independent`), each counted once, divided by all dependencies from the project's code to the project's code. Cycles are not violations here, and dependencies on external packages count in neither number.

Group coupling and the violation share need an architecture file, found as `check` finds it or given with `--rules`. Without `--view` they are computed for every view, one block each. Test code is left out unless `--tests`, as the rules leave it out. With `--before <model>`, each metric shows its earlier value and the change. The earlier model is grouped and checked with the current architecture file, and an element on one side only counts on that side. When the `analysis` of the two models names other tools or extractor versions, `metrics` warns that some changes may come from the scanner. It prints text, or versioned JSON with `--format json`, and exits 0, or 2 on misuse ([[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]]).

The viewer shows the coupling of each group and module and the cycle counts. These are the values of the architecture file's views at scan time: a view the user edits in the viewer or makes there shows no coupling, and a note says to rescan. A scan with `--before <model>` writes the earlier values into the viewer too, which then shows each change, and the numbers follow the viewer's Tests toggle. The core computes the numbers once for both.

The cycle share and the violation share follow the Modularity Maturity Index of Carola Lilienthal, the coupling Robert C. Martin. Size balance, metric columns for every row, and an MCP tool are [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]]. ACD, NCCD and the violations per rule ([[FR-115-summarise-the-violations-by-rule]]) are not part of this requirement.

> [!assumption] That a group's others are the innermost groups outside it, that an element on one side only counts on that side, and the attribution of the coupling to Robert C. Martin are the agent's wording. The source names the measures and the unit, not these details.

## Acceptance criteria

- [ ] On the fixture with its architecture file, `metrics` gives `svc` Ca 2 (`app`, `dom`), Ce 1 (`dom`) and instability 0.33, `dom` Ca 3, Ce 1 and 0.25, `infra` Ca 1, Ce 1 and 0.5, `app` Ca 0, Ce 3 and 1, `core` Ca 2, Ce 0 and 0, and the module `fixture` "–".
- [ ] It counts 14 references from `svc` to `dom`, 2 from `dom` to `svc`, 4 from `app` to `svc` and 5 from `app` to `dom`.
- [ ] It finds one package cycle of 2 packages, a package share of 2 of the 6 packages that hold files, and no file or type cycle.
- [ ] The violation share is 2 of 75: the two dependencies of `Order.total` on `com.example.service` break `layering` and `domain-pure` and count once. With `--tests` it is 2 of 83.
- [ ] After `OrderService.place` starts to call `InMemoryOrderRepository.save`, `metrics --before <model of the unchanged fixture>` shows `svc` Ce 1 → 2, 3 references from `svc` to `infra`, the package cycle 2 → 3 packages and the violation share 2 → 5 of 75 → 78.
- [ ] With two models whose `analysis` names different extractor versions, `metrics --before` prints the warning.
- [ ] `--format json` holds the same numbers as the text, and instability "–" is `null`.
- [ ] In the viewer of the fixture the groups and the module show the same coupling as the command line. On a copy of the fixture where `OrderTest` calls `InMemoryOrderRepository`, `dom` shows Ce 1 with the Tests toggle off and Ce 2 with it on, as `metrics` and `metrics --tests` do.
- [ ] After the user moves an element to another group in the viewer, the coupling of that view is hidden and the note to rescan appears.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
