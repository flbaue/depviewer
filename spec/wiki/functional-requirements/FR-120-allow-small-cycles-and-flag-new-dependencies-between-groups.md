---
id: FR-120
type: functional-requirement
title: Allow small cycles and flag new dependencies between groups
status: draft
created: 2026-12-14
updated: 2026-12-14
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]", "[[BB-015-mcp-server]]"]
priority: Could
lane: backbone
order: 3
goal: ["[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]"]
delivery:
delivery-checked:
---

# Allow small cycles and flag new dependencies between groups

## Rationale

A limit on the size of a cycle keeps the big tangles out where every small cycle cannot be fixed at once. A warning on each new pair of groups points a reviewer at new coupling without a number anyone has to choose ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

- **`no-cycles` takes an optional `max`**, the number of elements a cycle may hold, 1 when it is missing, so a rule without it works as before. A cycle at the rule's level with more elements is a violation, found, reported, marked by `check --before` and accepted by a baseline as `no-cycles` violations are ([[FR-032-report-cycles-as-violations]]). `query allowed` says "not allowed" when a dependency would make a cycle hold more than `max` elements, or lies inside a cycle that already does.
- **A new rule kind `no-growth`** flags new coupling. With `check --before <model>`, each pair of innermost groups of the rule's view with a dependency from the one to the other that the earlier model does not have is a violation. The earlier model is grouped with the current architecture file, so a change to the architecture file alone makes no pair new. Its place is its references, as `check --before` marks new references ([[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]), and its fingerprint names the view, the rule and the two groups. The group ids of a view with a `no-growth` rule may not contain `|`, as view and rule ids may not already. Its severity is `warning` unless the rule says otherwise. Without `--before`, the rule is skipped with a note. `check --update-baseline --before <model>` and the MCP tool `update_baseline` with `before` record its violations, A run without `--before` does not count them as resolved, and `check --update-baseline` without `--before` keeps them, as it keeps the entries of views left out with `--view`. Once the pair is on `main`, the next earlier model has it and the baseline entry turns resolved. `query allowed` says "not allowed" under `no-growth` when a dependency would join two innermost groups that have no dependency yet in the current model.

`no-growth` takes `severity`, `description`, `tests` and `edgeKinds` as the other rules do. Both appear in the text, JSON and SARIF reports, in `describe` and in the viewer. The MCP server carries them through its `check`, `is_allowed` and `update_baseline` tools.

## Acceptance criteria

- [ ] On the fixture with its package cycle of `com.example.domain` and `com.example.service`, `no-cycles` at package level reports the cycle with `max: 1` and without `max`, and nothing with `max: 2`.
- [ ] After `OrderService.place` starts to call `InMemoryOrderRepository.save`, the same rule with `max: 2` reports the cycle of 3 packages, and `check --before` marks the references at `OrderService.java:21` as new.
- [ ] With only a `no-cycles` rule with `max: 2` at package level, `query allowed` on the unchanged fixture answers "not allowed" for `OrderService` to `InMemoryOrderRepository`, and "allowed" with `max: 3`.
- [ ] On the changed fixture, `check --before <model of the unchanged fixture>` with a `no-growth` rule on the view `layers` reports `svc` to `infra` as a warning at `OrderService.java:21`, and no other pair.
- [ ] `check --update-baseline --before <model of the unchanged fixture>` records that violation, the next `check --before` reports it as baselined, and a `check` without `--before` neither reports it nor counts it as resolved.
- [ ] The same `no-growth` rule without `--before` reports nothing and prints a note that it was skipped.
- [ ] With only that `no-growth` rule, `query allowed` on the unchanged fixture answers "not allowed" for `OrderService` to `InMemoryOrderRepository` and "allowed" for `OrderService` to `Order`.
- [ ] `check --update-baseline` without `--before` keeps the recorded `no-growth` entry.
- [ ] The MCP tool `update_baseline` with `before` records the same violation as the command line.
- [ ] A `no-cycles` rule with `max` 0 or a string exits 2.
- [ ] An architecture file with a `no-growth` rule on a view with a group id that holds `|` exits 2, and the same file without that rule is valid.
- [ ] Both violations appear in the text, JSON and SARIF reports with their places, `describe` explains both rules in words, and the viewer marks their arcs as it marks those of `no-cycles`.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
