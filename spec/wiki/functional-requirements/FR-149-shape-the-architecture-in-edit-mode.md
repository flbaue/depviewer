---
id: FR-149
type: functional-requirement
title: Shape the architecture in edit mode
status: draft
created: 2026-12-23
updated: 2026-12-23
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: feature
parent: []
building-blocks: ["[[BB-018-edit-server]]", "[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Should
lane: backbone
order:
goal: ["[[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]", "[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]"]
delivery:
delivery-checked:
---

# Shape the architecture in edit mode

## Rationale

[[STK-001-software-architects]] want to look at the structure, sort the code into the intended groups, define the rules and save them, so that CI and agents enforce them. The viewer file cannot save into the project, scan again or check a rule, and rules can be written only as JSON.

## Requirement

`depviewer edit` opens a project in [[DT-032-edit-mode]]. It serves four use cases:

1. **Start** an architecture file for an existing project.
2. **Design** a target structure: group code, define rules and see what they break.
3. **Maintain** it: place new code, adjust patterns and rules, accept violations.
4. **Work with an agent:** it moves the code, the user rescans and sees the violations go down. Each can review and correct what the other changed in the architecture ([[FR-158-review-changes-to-the-architecture-one-by-one]]), and an agent can do whatever edit mode offers ([[FR-159-let-agents-edit-the-architecture-as-developers-do]]).

Edit mode never changes source code: a group says where code should belong. Commits stay with the user.

## Out of scope

Several people editing together, access from other machines and a hosted service. Teams share the files through Git.

## Hierarchy

- **Parent:** none.
- **Children:** see `parent:` backlinks.
