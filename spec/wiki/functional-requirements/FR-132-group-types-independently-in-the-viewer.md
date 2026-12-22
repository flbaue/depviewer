---
id: FR-132
type: functional-requirement
title: Group types independently in the viewer
status: draft
created: 2026-12-22
updated: 2026-12-22
sources: ["[[SRC-064-chat-group-types-in-the-viewer]]"]
related: ["[[FR-131-keep-classes-with-the-same-name-in-different-source-sets]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-040-show-rule-violations-in-the-viewer]]"]
building-blocks: ["[[BB-013-viewer]]", "[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order: 4
goal: []
delivery:
delivery-checked:
---

# Group types independently in the viewer

## Rationale

A developer investigating a violation needs to see which group each type belongs to, even when two types share a file ([[ISS-022-is-the-t-key-a-persisted-view-key-and-does-the-viewer-group]]).

## Requirement

For the same scan and view, the viewer places each project type in the group that `check` selects under [[FR-028-decide-each-elements-group-by-precedence]]. A manual assignment wins over a direct pattern match. When neither applies, the type inherits from its nearest eligible ancestor. Members follow their type.

Users can assign a type through the same controls as a file ([[FR-023-assign-code-to-groups]]). The viewer stores the [[DT-012-persisted-view-key]] `T:<module>:<qualified name>` in `assign`. The core supplies type matches and exclusions as in [[FR-041-show-pattern-assignments-as-by-pattern]]. The file keeps its own group.

Copies of a type in several source sets of one module share one key ([[FR-131-keep-classes-with-the-same-name-in-different-source-sets]]), so an assignment or a match moves all of them together, as in `check`.

See [[QR-014-the-viewer-ci-and-agents-agree-on-groups-and-rule-violations]] for the cross-interface check.

## Acceptance criteria

- [ ] Put `Orders.kt` in Application. Assign `T:shop:orders.Repository` to Infrastructure. Only `Repository` and its members move there. `OrderService` stays in Application. Each type appears once and both groups agree with `check`.
- [ ] A `type:` match places `Repository` in Infrastructure. Drag it to ungrouped and verify its assignment is `""`. Remove the override and the pattern applies again. A type excluded from its file’s group does not inherit that group.
- [ ] Reload the browser and round-trip an exported view through import and `--views`. Manual type assignments survive. Computed matches and exclusions stay out of the export ([[FR-043-keep-rules-and-patterns-on-export]]).
- [ ] Open an older view without type assignments or type matches. Its groups and saved keys stay unchanged.
- [ ] In module `app`, declare `Config` in `src/debug/java` and `src/release/java`. Assign `T:app:Config` to Infrastructure. Both copies and their members move there, each file keeps its group, and both groups agree with `check`.

## Hierarchy

- **Parent:** [[FR-040-show-rule-violations-in-the-viewer]]
- **Children:** none.
