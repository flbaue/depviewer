---
id: FR-151
type: functional-requirement
title: Group code on a draft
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

# Group code on a draft

## Rationale

Trying a structure must be quick, and the effect of each step visible, without touching the file others use.

## Requirement

The app edits the [[DT-033-draft]] with the controls the viewer had: create, rename, duplicate and delete views, create and nest groups ([[FR-022-create-views-and-nested-groups]]), assign code by dragging ([[FR-023-assign-code-to-groups]]) and in the details ([[FR-137-assign-code-to-a-group-from-the-details]]), types included ([[FR-132-group-types-independently-in-the-viewer]]), and edit a group's patterns, one selector per line ([[FR-087-edit-patterns-in-the-viewer]]).

- **The core decides.** After each change it resolves the patterns and groups and checks the rules on the scanned model, without a new scan ([[CON-005-selectors-are-resolved-only-in-the-scanner-core]]). The app shows the new groups and violations, and how many violations the change added or removed.
- **A line that is no selector** is named and not taken into the draft.
- **Undo and redo** work step by step back to the last opened or saved state. *Discard* returns to that state at once.
- **Leaving** the page with unsaved changes asks first. Reloading the page keeps the draft. Ending the process loses it.

## Acceptance criteria

- [ ] In the fixture, dragging `com.example.notify` to Service shows the group and violations that `check` reports for the saved file, without a new scan.
- [ ] A pattern `package:com.example.domain.**` places the packages it selects right after it is entered.
- [ ] Three changes and three undos give the opened state, and a redo brings the first change back.
- [ ] After a change, a reload of the page shows the draft, and the architecture file is byte-identical.
- [ ] With the keyboard alone, a user assigns a package to a new group and undoes it.

## Hierarchy

- **Parent:** [[FR-149-shape-the-architecture-in-edit-mode]]
- **Children:** none.
