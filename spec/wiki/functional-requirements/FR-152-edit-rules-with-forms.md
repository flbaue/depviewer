---
id: FR-152
type: functional-requirement
title: Edit rules with forms
status: draft
created: 2026-12-23
updated: 2026-12-23
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-149-shape-the-architecture-in-edit-mode]]"]
building-blocks: ["[[BB-018-edit-server]]", "[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Should
lane: backbone
order:
goal: ["[[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]", "[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]"]
delivery:
delivery-checked:
---

# Edit rules with forms

## Rationale

Rules exist only as JSON today, and nobody sees what a rule breaks before running `check`.

## Requirement

A panel lists the rules of the view with severity and number of violations. Each of the six kinds has a small form with its options, `severity` and `description`: `layers` ([[FR-030-enforce-a-layer-order]]), `forbid`, `allow-only` and `independent` ([[FR-031-forbid-allow-only-or-separate-dependencies]]), `no-cycles` ([[FR-032-report-cycles-as-violations]]) and `no-ungrouped` ([[FR-033-require-every-element-to-be-grouped]]). Rules can be added, changed and deleted.

- **From the picture.** The details of an arc between two groups offer *Forbid this dependency*. A group offers *May only depend on…*. The view offers its present order of groups as `layers`.
- **Effect first.** While a form is open, it shows how many violations the rule would give, by the core's own check. The user then takes the rule into the draft or cancels.
- **Invalid rules** are refused with the message `check` gives, and never reach the draft.
- **Deleting a group** that rules name says which ones, and asks before it changes or deletes them.

## Acceptance criteria

- [ ] For each of the six kinds, a rule made with its form, saved and checked with `depviewer check`, gives the number of violations the form showed.
- [ ] From the arc from Domain to Service in the fixture, *Forbid this dependency* opens a `forbid` form with both groups filled in.
- [ ] Cancelling a form leaves the draft unchanged.
- [ ] The `no-cycles` rule that `depviewer init` writes can be changed to level `file`.
- [ ] Deleting a group named in a `layers` rule names that rule before anything changes.

## Hierarchy

- **Parent:** [[FR-149-shape-the-architecture-in-edit-mode]]
- **Children:** none.
