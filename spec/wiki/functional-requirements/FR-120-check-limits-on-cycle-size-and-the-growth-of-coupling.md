---
id: FR-120
type: functional-requirement
title: Check limits on cycle size and the growth of coupling
status: draft
created: 2026-12-14
updated: 2026-12-14
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Could
lane: backbone
order: 3
goal: ["[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]"]
delivery:
delivery-checked:
---

# Check limits on cycle size and the growth of coupling

## Rationale

A limit on the size of a cycle keeps the big tangles out, and a ratchet against the earlier model stops the structure from eroding without a number anyone has to choose ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

> [!assumption] In older code `no-cycles` reports every small cycle, so teams turn it off. No source says so.

## Requirement

The architecture file takes two more rule kinds for `check` ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]):

- `max-cycle-size` with `level` (`package`, `file` or `type`), `max` and optionally `within`, like `no-cycles`: each cycle at that level, as `no-cycles` finds it, ungrouped code included, that holds more than `max` elements is a violation, with its members and the references between them.
- `no-growth`, with `level` for cycles (`package` by default): with `check --before <model>`, each dependency from a group to another group of the rule's view that the earlier model does not have is a violation. Only the innermost groups count, not their parents. Its place is its references, as `check --before` marks new references ([[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]), and its fingerprint names the view, the rule and the two groups. A cycle at that level that holds more elements than the largest cycle of the earlier model is a violation too. Without `--before`, the rule is skipped with a note.

Both take `severity`, `description`, `tests` and `edgeKinds` as the other rules do, so test code is left out by default. They appear in the text, JSON and SARIF reports, in `describe`, in the viewer and in `query allowed`, which says "not allowed" when a dependency would grow a cycle past `max` or add a new pair of groups under `no-growth`. Cycles are counted as `depviewer metrics` counts them ([[FR-058-compute-structure-metrics-and-trends]]).

## Acceptance criteria

- [ ] On the fixture with its package cycle of `com.example.domain` and `com.example.service`, `max-cycle-size` with `level: package` and `max: 1` reports that cycle with its members, and with `max: 2` reports nothing.
- [ ] After `OrderService.place` starts to call `InMemoryOrderRepository.save`, `check --before <model of the unchanged fixture>` with a `no-growth` rule on the view `layers` reports `svc` to `infra` at `OrderService.java:21`, not `core` to `infra`, and the cycle grown from 2 to 3 packages.
- [ ] The same `no-growth` rule without `--before` reports nothing and prints a note that it was skipped.
- [ ] Both violations appear in the JSON and SARIF reports with their places, and a baseline accepts the `no-growth` violation until the pair of groups changes.
- [ ] `query allowed` answers "not allowed" for `OrderService` to `InMemoryOrderRepository` under `max-cycle-size` with `max: 2`.
- [ ] `describe` explains both rules in words, and the viewer marks the arcs of both violations as it marks those of `no-cycles`.

## Hierarchy

- **Parent:** see `parent:`.
- **Children:** none.

## History
