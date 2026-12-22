---
id: FR-120
type: functional-requirement
title: Allow small cycles and flag new dependencies between groups
status: draft
created: 2026-12-14
updated: 2026-12-22
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]", "[[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]"]
related: ["[[ISS-059-later-viewer-requirements-do-not-fit-the-redesigned-viewer]]"]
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

A limit on the size of a cycle lets a team keep the small cycles it cannot fix at once and still stop the big tangles. A warning on each new pair of groups points a reviewer at new coupling without a number anyone has to choose ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

- **`no-cycles` takes an optional `max`**, the number of elements a cycle may hold, a whole number of at least 1, and 1 when it is missing, so a rule without it works as before. A cycle at the rule's level with more elements is a violation, found, reported, marked by `check --before` and accepted by a baseline as `no-cycles` violations are ([[FR-032-report-cycles-as-violations]]). A cycle whose elements all belong to one cycle in the baseline of the same rule counts as baselined, so a tangle that shrinks does not fail as new. `query allowed` says "not allowed" when a dependency would make a cycle hold more than `max` elements, or lies inside a cycle that already does.
- **A new rule kind `no-growth`** flags new coupling. With `check --before <model>`, each pair of innermost groups of the rule's view with a dependency from the one to the other that the earlier model does not have is a violation. The earlier model is grouped with the current architecture file, so a change to the architecture file alone makes no pair new. Its place is the new dependencies of the pair, as `check --before` marks them ([[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]), and its fingerprint names the view, the rule and the two groups. The group ids of a view with a `no-growth` rule may not contain `|`, as view and rule ids may not already. Its severity is `warning` unless the rule says otherwise. Without `--before`, the rule is skipped with a note. A team accepts a new pair by listing it in the rule's `allow`, such as `[{"from": "svc", "to": "infra"}]`, and not through the baseline. A group in `allow` stands for itself and its subgroups, and a group id that the view does not have exits 2. `check --update-baseline` takes no `--before`, as today, so no `no-growth` violation reaches a baseline. `query allowed` says "not allowed" under `no-growth` when a dependency would join two innermost groups that have no dependency yet in the current model and are not in `allow`.
- **`check --before` warns** when the `analysis` of the two models names other tools or extractor versions, because a new scanner can make dependencies and pairs look new.

`no-growth` takes `severity`, `description`, `tests`, `edgeKinds` and `allow`. Both rules appear in the text, JSON and SARIF reports, in `describe` and in the viewer. There every new dependency of a `no-growth` pair breaks the rule, also one that points downward ([[FR-141-label-the-arcs-and-rows-that-break-rules]]). The MCP server carries them through its `check` and `is_allowed` tools. `docs/code-review.md` shows a workflow that scans the base commit in the same job and passes the model to `check --before` through the GitHub Action's `args`.

## Acceptance criteria

- [ ] On the fixture with its package cycle of `com.example.domain` and `com.example.service`, `no-cycles` at package level reports the cycle with `max: 1` and without `max`, and nothing with `max: 2`.
- [ ] After `OrderService.place` starts to call `InMemoryOrderRepository.save`, the same rule with `max: 2` reports the cycle of 3 packages, and `check --before` marks the dependencies at `OrderService.java:21` as new.
- [ ] With a baseline written on the changed fixture and `max: 1`, `check` on the unchanged fixture reports its cycle of 2 packages as baselined, because both packages are in the baselined cycle.
- [ ] With only a `no-cycles` rule with `max: 2` at package level, `query allowed` on the unchanged fixture answers "not allowed" for `OrderService` to `InMemoryOrderRepository`, and "allowed" with `max: 3`. On the changed fixture it answers "not allowed" for `InMemoryOrderRepository` to `OrderService`, which lies inside the cycle of 3 packages.
- [ ] On the changed fixture, `check --before <model of the unchanged fixture>` with a `no-growth` rule on the view `layers` reports `svc` to `infra` as a warning at `OrderService.java:21`, and no other pair. With `allow: [{"from": "svc", "to": "infra"}]` it reports nothing.
- [ ] `check --update-baseline --baseline <file> --before <model of the unchanged fixture>` still exits 2, with the message that `--before` does not apply to `--update-baseline`. With `allow: [{"from": "core", "to": "infra"}]` the rule reports nothing, because `svc` is in `core`, and with `allow: [{"from": "svc", "to": "nope"}]` the architecture file exits 2.
- [ ] The same `no-growth` rule without `--before` reports nothing and prints a note that it was skipped.
- [ ] With only that `no-growth` rule, `query allowed` on the unchanged fixture answers "not allowed" for `OrderService` to `InMemoryOrderRepository` and "allowed" for `OrderService` to `Order`.
- [ ] `check --before` with a model whose `analysis` names another extractor version prints the warning.
- [ ] A `no-cycles` rule with `max` 0, −1, 2.5 or a string exits 2.
- [ ] An architecture file with a `no-growth` rule on a view with a group id that holds `|` exits 2, and the same file without that rule is valid.
- [ ] Both violations appear in the text, JSON and SARIF reports with their places, `describe` explains both rules in words, and the viewer marks the arc of every new dependency of a `no-growth` pair, whatever its direction, as it marks those of any other rule.
- [ ] `docs/code-review.md` shows the workflow that scans the base commit and passes it to `check --before`.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
