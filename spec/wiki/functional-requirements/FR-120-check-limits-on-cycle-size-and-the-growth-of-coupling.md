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
- `no-growth`, with `level` for cycles (`package` by default): with `check --before <model>`, each pair of innermost groups of the rule's view with a dependency from the one to the other that the earlier model does not have is a violation. Parent groups do not count. Its place is its references, as `check --before` marks new references ([[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]), and its fingerprint names the view, the rule and the two groups. A cycle at that level that holds more elements than the largest cycle of the earlier model is a violation too. Without `--before`, the rule is skipped with a note.

Both take `severity`, `description`, `tests` and `edgeKinds` as the other rules do, so test code is left out by default. They appear in the text, JSON and SARIF reports, in `describe` and in the viewer. `query allowed` says "not allowed" when a dependency would grow a cycle past `max`. Cycles are found as `no-cycles` finds them, with the rule's own `tests`, `edgeKinds` and `within`. The MCP server carries both rules through its `check` and `is_allowed` tools, which wrap the command line.

## Acceptance criteria

- [ ] On the fixture with its package cycle of `com.example.domain` and `com.example.service`, `max-cycle-size` with `level: package` and `max: 1` reports that cycle with its members, and with `max: 2` reports nothing.
- [ ] After `OrderService.place` starts to call `InMemoryOrderRepository.save`, `check --before <model of the unchanged fixture>` with a `no-growth` rule on the view `layers` reports `svc` to `infra` at `OrderService.java:21`, not `core` to `infra`, and the cycle grown from 2 to 3 packages.
- [ ] The same `no-growth` rule without `--before` reports nothing and prints a note that it was skipped.
- [ ] Both violations appear in the JSON and SARIF reports with their places.
- [ ] With an architecture file that holds only a `max-cycle-size` rule at package level, `query allowed` answers "not allowed" for `OrderService` to `InMemoryOrderRepository` with `max: 2` and names that rule, and "allowed" with `max: 3`.
- [ ] `describe` explains both rules in words, and the viewer marks the arcs of both violations as it marks those of `no-cycles`.

## Hierarchy

- **Parent:** see `parent:`.
- **Children:** none.

> [!note] Open points
> Open: whether `check --update-baseline` takes `--before` so a baseline can accept a `no-growth` violation (today it refuses `--before`), and what `query allowed`, which has no `--before`, answers under `no-growth`. Both need the maintainer.

> [!assumption] The default `level: package` of `no-growth` is the agent's proposal.

## History
