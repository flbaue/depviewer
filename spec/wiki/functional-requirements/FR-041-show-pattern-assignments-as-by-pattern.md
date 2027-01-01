---
id: FR-041
type: functional-requirement
title: Show pattern assignments as by pattern
status: review
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-064-chat-group-types-in-the-viewer]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-040-show-rule-violations-in-the-viewer]]"]
building-blocks: ["[[BB-013-viewer]]", "[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order: 1
goal: []
delivery: implemented
delivery-checked: "2027-01-01T06:16:39+00:00"
---

# Show pattern assignments as by pattern

## Rationale

The viewer does not match patterns itself ([[CON-005-selectors-are-resolved-only-in-the-scanner-core]]), but users must see why an element is in a group.

## Requirement

The scanner resolves all `match` selectors and embeds them per view next to `assign`, which keeps its format: `matched` holds each element's first group whose pattern selects it directly, and `excluded` the groups its `!` selectors keep it out of. The viewer decides each element's group in the order of [[FR-028-decide-each-elements-group-by-precedence]], so it shows the same groups as `check`, and labels a group that comes from a pattern "by pattern". Types are included ([[FR-132-group-types-independently-in-the-viewer]]). In [[DT-032-edit-mode]] dragging an element, also to ungrouped, creates a manual assignment that overrides the pattern, labelled "manual (overrides pattern)". Removing that assignment brings back the pattern's group.

## Acceptance criteria

- [ ] `OrderRepository` shows in Domain labelled "by pattern". In edit mode, dragged to ungrouped, it shows as "manual (overrides pattern)", and removing that assignment shows it in Domain again.

## Hierarchy

- **Parent:** [[FR-040-show-rule-violations-in-the-viewer]]
- **Children:** none.
