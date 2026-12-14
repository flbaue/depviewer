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
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 3
goal: ["[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]"]
delivery:
delivery-checked:
---

# Check limits on cycle size and the growth of coupling

## Rationale

In older code `no-cycles` reports every small cycle, so teams turn it off. A limit on the size of a cycle keeps the big tangles out, and a ratchet against the earlier model stops the structure from eroding without a number anyone has to choose ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

The architecture file takes two more rule kinds, which `check` applies to the groups of the rule's view like the other rules, with ungrouped code left out ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]):

- `max-cycle-size` with `level` (`package`, `file` or `type`) and `max`: each cycle at that level, as `no-cycles` finds it, that holds more than `max` elements is a violation.
- `no-growth` with `level`: with `check --before <model>`, a group that depends on more other groups than in the earlier model is a violation, and so is a cycle at that level that holds more elements than the largest cycle of the earlier model. Without `--before`, the rule is skipped with a note.

Both take `severity`, `description` and `tests` as the other rules do, and appear in the text, JSON and SARIF reports, in `describe` and in the viewer. The numbers are those of `depviewer metrics` ([[FR-058-compute-structure-metrics-and-trends]]).

## Acceptance criteria

- [ ] On the fixture with its package cycle, `max-cycle-size` with `level: package` and `max: 1` reports that cycle with its members, and with `max` set to the cycle's size reports nothing.
- [ ] After `OrderService.place` starts to call `InMemoryOrderRepository.save`, `check --before <model of the unchanged fixture>` with a `no-growth` rule at package level reports the group of `OrderService` that now depends on one more group, and the grown cycle.
- [ ] The same `no-growth` rule without `--before` reports nothing and prints a note that it was skipped.
- [ ] `describe` explains both rules in words, and the viewer marks the arcs of a `max-cycle-size` violation as it marks those of `no-cycles`.

## Hierarchy

- **Parent:** see `parent:`.
- **Children:** none.

## History
