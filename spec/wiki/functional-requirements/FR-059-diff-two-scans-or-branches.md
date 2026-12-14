---
id: FR-059
type: functional-requirement
title: Diff two scans or branches
status: draft
created: 2026-11-27
updated: 2026-12-14
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-050-chat-strategic-product-review]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: ["[[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]"]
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

`depviewer diff [--level module|package|file|type|group] [--rules <file>] [--view <id>] [--tests] [--format text|json] <before.json> <after.json>` compares two models and runs no Git: whoever runs it scans each side ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

- **Dependencies:** it lists the added and removed dependencies, rolled up to pairs of elements at `--level` with their number of references, as [[FR-113-summarise-dependencies-between-elements]] rolls them up. The default level is `package`, and `group` needs `--rules`. Two dependencies are the same when they join the same two elements with the same kind, whatever their line, as `check --before` matches them ([[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]).
- **Violations:** with an architecture file, found as `check` finds it or given with `--rules`, it checks both models with that file, every view with rules unless `--view`, and lists the added and the resolved violations, compared by the fingerprints a baseline uses ([[FR-039-accept-existing-violations-in-a-baseline]]).

Test code is left out unless `--tests`. When the `analysis` of the two models names other tools or extractor versions, `diff` warns that some changes may come from the scanner. It prints text, or versioned JSON with `--format json`, and exits 0, or 2 on misuse. The MCP server gets a `diff` tool that wraps it.

The viewer colours added and removed arcs. It gets the earlier side from a scan with `--before <model>`, which writes the added and removed dependencies into it, so the core computes them once for both. A removed dependency is drawn only when both its elements still exist.

To give CI the earlier model, the GitHub Action takes a `before` input, a model file such as a kept artifact of `main`, and `docs/code-review.md` shows how to keep the model of `main` ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Acceptance criteria

- [ ] On the fixture, after `OrderService.place` starts to call `InMemoryOrderRepository.save`, `diff` lists `com.example.service` → `com.example.infra` with 3 references as added and nothing as removed, and at `--level type` `OrderService` → `InMemoryOrderRepository` with 3 references.
- [ ] With the fixture's architecture file, it lists the `layering` violation from `svc` to `infra` and the grown `no-pkg-cycles` cycle as added, and the former cycle as resolved.
- [ ] At `--level group` it lists `svc` → `infra` with 3 references.
- [ ] A dependency that only moved to another line is neither added nor removed.
- [ ] A scan of the changed fixture with `--before <model of the unchanged fixture>` writes a viewer that colours the arcs at `OrderService.java:21` as added, and the reverse scan colours them as removed.
- [ ] With `--before` an earlier model that also holds a class `Extra` in `com.example.app` with a dependency on `Order`, the viewer draws no arc for that removed dependency.
- [ ] With two models whose `analysis` names different extractor versions, `diff` prints the warning.
- [ ] `--format json` holds the same items as the text, and the MCP tool `diff` returns that JSON.
- [ ] The GitHub Action with `before` set passes the model to `check --before`, and `docs/code-review.md` shows the recipe.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
