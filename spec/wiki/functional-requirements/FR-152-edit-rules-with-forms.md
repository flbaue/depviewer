---
id: FR-152
type: functional-requirement
title: Edit rules with forms
status: draft
created: 2026-12-23
updated: 2026-12-31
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
delivery: implemented
delivery-checked: "2026-12-31T05:46:09+00:00"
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

The maintainer decided on 2026-12-31, when the plan was approved:

- **Deleting a group** shows a choice per rule: change it or delete it. A rule that would be invalid without the group is deleted, and the app says why. A `no-cycles` rule within that group is deleted unless the user lets it check the whole project. All of it is one step.
- **The order as layers** takes the innermost groups, from top to bottom as shown.
- **Numbers** are all violations `check` finds. The accepted ones are named beside them.
- **The preview** shows only what the rule of the form breaks, in the tree and in the form.
- **The name** of a rule is suggested and can be changed. If the rule has accepted violations, the form says that they count as new under another name.
- ***Forbid this dependency*** is offered only when the arc joins exactly two groups and neither is in the other.
- ***May only depend on…*** starts with the group itself as the only allowed target. The form offers what the code uses today.

## Acceptance criteria

- [ ] For each of the six kinds, a rule made with its form, saved and checked with `depviewer check`, gives the number of violations the form showed.
- [ ] From the arc from Domain to Service in the fixture, *Forbid this dependency* opens a `forbid` form with both groups filled in.
- [ ] Cancelling a form leaves the draft unchanged.
- [ ] The `no-cycles` rule that `depviewer init` writes can be changed to level `file`.
- [ ] Deleting a group named in a `layers` rule names that rule before anything changes.

## Hierarchy

- **Parent:** [[FR-149-shape-the-architecture-in-edit-mode]]
- **Children:** none.
