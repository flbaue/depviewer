---
id: FR-059
type: functional-requirement
title: Diff two scans or branches
status: draft
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-050-chat-strategic-product-review]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]", "[[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]"]
related: ["[[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]", "[[ISS-059-later-viewer-requirements-do-not-fit-the-redesigned-viewer]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]", "[[BB-015-mcp-server]]"]
priority: Could
lane: backbone
order: 2
goal: []
delivery:
delivery-checked:
---

# Diff two scans or branches

## Rationale

Reviewers want to see what structure a branch changes.

## Requirement

`depviewer diff [--level module|package|file|type|group] [--rules <file>] [--view <id>] [--tests | --no-tests] [--format text|json] <before.json> <after.json>` compares two models and runs no Git: whoever runs it scans each side ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

- **Dependencies:** it lists the added and removed dependencies, rolled up to pairs of elements at `--level` as [[FR-113-summarise-dependencies-between-elements]] rolls them up, each pair with the sum of the counts of its dependencies. An added pair is `new` when the earlier model has no dependency between its two elements, and `grown` when it has. A removed pair is `gone` when the later model has no dependency between them, and `shrunk` when it has. The default level is `package`. Two dependencies are the same when they join the same two elements with the same kind, whatever their line, as `check --before` matches them ([[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]).
- **Groups:** `--level group` rolls up to the innermost groups of one view and shows ungrouped code as `(ungrouped)`. It needs `--rules`, and `--view` when the architecture file has more than one view.
- **Violations:** with `--rules`, it checks both models with that file, every view with rules unless `--view`, and lists the added and the resolved violations, compared by the fingerprints a baseline uses ([[FR-039-accept-existing-violations-in-a-baseline]]).

Test code is left out by default or with `--no-tests`, and counts with `--tests`. Both together exit 2. When the `analysis` of the two models names other tools or extractor versions, `diff` warns that some changes may come from the scanner. It prints text, or JSON with `--format json`: `format` (1), `level`, `added` and `removed`, each a list of pairs with `from`, `to`, `count` and `pair` (`new` or `grown` in `added`, `gone` or `shrunk` in `removed`), and with `--rules` `violations` with `added` and `resolved` in the form of `check`'s JSON report. It exits 0, or 2 on misuse or an invalid model or architecture file. The MCP server gets a `diff` tool that wraps it.

In a viewer with an earlier side, the focus Cycles ([[FR-140-switch-the-viewer-between-rules-and-cycles]]) marks added and removed arcs. Added arcs are solid and labelled `added`, removed arcs are dashed and labelled `removed`, so colour is not the only sign ([[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]]). Red keeps its meaning there, an upward arc that closes a cycle. It gets the earlier side from a scan with `--before <model>`, which writes the added and removed dependencies into the views part embedded in the page, next to the violations, and not into the model written with `-o`. The core computes them once for both. A removed dependency is drawn only when both its elements still exist, and levelization, cycles and counts leave it out.

## Acceptance criteria

- [ ] On the fixture, after `OrderService.place` starts to call `InMemoryOrderRepository.save`, `diff` lists `com.example.service` → `com.example.infra` as a `new` pair with count 3 and nothing as removed, and at `--level type` `OrderService` → `InMemoryOrderRepository` with count 3.
- [ ] When `OrderService.place` also calls `order.total()`, `com.example.service` → `com.example.domain` is a `grown` pair, and the reverse `diff` lists it as `shrunk`. The reverse `diff` of the first change lists `com.example.service` → `com.example.infra` as `gone`.
- [ ] With `--rules` the fixture's architecture file, it lists the `layering` violation from `svc` to `infra` and the grown `no-pkg-cycles` cycle as added, and the former cycle as resolved.
- [ ] At `--level group` with `--rules`, it lists `svc` → `infra` as a `new` pair with count 3. Without `--rules` it exits 2, and with a second view in the architecture file and no `--view` it exits 2.
- [ ] A dependency that only moved to another line is neither added nor removed.
- [ ] With an added call in a test class, `diff` lists it only with `--tests`, and `--tests --no-tests` exits 2.
- [ ] A scan of the changed fixture with `--before <model of the unchanged fixture>` writes a viewer that marks the arcs from `OrderService` to `InMemoryOrderRepository` as added. A scan of the unchanged fixture with `--before <model of the changed fixture>` marks the same arcs as removed and counts no cycle of three packages.
- [ ] With `--before` an earlier model that also holds a class `Extra` in `com.example.app` with a dependency on `Order`, the viewer draws no arc for that removed dependency.
- [ ] With two models whose `analysis` names different extractor versions, `diff` prints the warning.
- [ ] `--format json` holds the items of the text under the fields above, and the MCP tool `diff` returns that JSON.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
