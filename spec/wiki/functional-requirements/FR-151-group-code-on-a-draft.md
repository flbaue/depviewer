---
id: FR-151
type: functional-requirement
title: Group code on a draft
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
delivery-checked: "2026-12-26T18:36:16+00:00"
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

The maintainer decided on 2026-12-26, when the plan was approved:

- **A start is a step.** So is a first group without a start. Undo leads back to the two starts of [[FR-150-open-a-project-in-edit-mode]].
- **Wrong lines** stay in the field. The other lines of the field are taken.
- **A group that rules name** is not deleted, and the app names the rules, until [[FR-152-edit-rules-with-forms]] offers to change them. It does since 2026-12-31.
- **A reload** with unsaved changes asks too, because a browser does not tell it from leaving.
- **Choosing a view** is no step. Importing views is one.
- **What differs from the file** is not listed in edit mode, and no button takes the file's version, until [[FR-153-save-the-draft-to-the-architecture-file]] and [[FR-158-review-changes-to-the-architecture-one-by-one]] compare both. Undo and *Discard* take their place.
- **Another model** opened in the page never changes the draft.

## Acceptance criteria

- [x] In the fixture, dragging `com.example.notify` to Service shows the group and violations that `check` reports for the saved file, without a new scan.
- [x] A pattern `package:com.example.domain.**` places the packages it selects right after it is entered.
- [x] Three changes and three undos give the opened state, and a redo brings the first change back.
- [x] After a change, a reload of the page shows the draft, and the architecture file is byte-identical.
- [x] With the keyboard alone, a user assigns a package to a new group and undoes it.

## Hierarchy

- **Parent:** [[FR-149-shape-the-architecture-in-edit-mode]]
- **Children:** none.
