---
id: FR-151
type: functional-requirement
title: Group code on a draft
status: draft
created: 2026-12-23
updated: 2027-01-01
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]", "[[SRC-078-chat-the-built-steps-of-m13-to-revisit]]"]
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
delivery-checked: "2027-01-01T17:25:31+00:00"
---

# Group code on a draft

## Rationale

Trying a structure must be quick, and the effect of each step visible, without touching the file others use.

## Requirement

The app edits the [[DT-033-draft]] with the controls the viewer had: create, rename, duplicate and delete views, create and nest groups ([[FR-022-create-views-and-nested-groups]]), assign code by dragging ([[FR-023-assign-code-to-groups]]) and in the details ([[FR-137-assign-code-to-a-group-from-the-details]]), types included ([[FR-132-group-types-independently-in-the-viewer]]), and edit a group's patterns, one selector per line ([[FR-087-edit-patterns-in-the-viewer]]).

- **The core decides.** After each change it resolves the patterns and groups and checks the rules on the scanned model, without a new scan ([[CON-005-selectors-are-resolved-only-in-the-scanner-core]]). The app shows the new groups and violations, and how many violations the change added or removed.
- **The effect next to the choice.** When the last step changed the selected element or group and added or removed violations, the details show how many, the rules, the new violations and *Undo*, whether the step was a choice in the details or a drag. The next step or selection takes this away. Rows that were open stay open ([[SRC-078-chat-the-built-steps-of-m13-to-revisit]]).
- **A new group** is selected once it has its name. One made from the details of an element leaves the element selected, as in [[FR-137-assign-code-to-a-group-from-the-details]]. While a group is empty, its details offer the code that is in no group, each with *Add*, 20 entries at a time. After the first one the list stays until the user selects something else ([[SRC-078-chat-the-built-steps-of-m13-to-revisit]]).
- **A line that is no selector** is named and not taken into the draft. When the word before the colon is an abbreviation or a typo of `module`, `package`, `path`, `type` or `ext`, as in `pkg:com.example.notify`, the app suggests the line with the right word, and *Use it* takes it. Other wrong lines get no suggestion. *Save* names the lines it left out ([[SRC-078-chat-the-built-steps-of-m13-to-revisit]]).
- **Undo and redo** work step by step back to the last opened or saved state. *Discard* returns to that state at once.
- **Leaving** the page with unsaved changes asks first. Reloading the page keeps the draft. Ending the process loses it.

The maintainer decided on 2026-12-26, when the plan was approved:

- **A start is a step.** So is a first group without a start. Undo leads back to the two starts of [[FR-150-open-a-project-in-edit-mode]].
- **Wrong lines** stay in the field. The other lines of the field are taken.
- **A group that rules name** is not deleted, and the app names the rules, until [[FR-152-edit-rules-with-forms]] offers to change them.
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
- [ ] In the fixture, after `com.example.notify` goes to Domain, its details show the added violations, the rules they break and *Undo*, both after a choice in the details and after a drag. The packages that were open stay open. Selecting another element takes the effect away.
- [ ] After a new group gets its name, its details show. They list the code in no group, and *Add* puts an entry into the group. With more than 20 entries the list shows 20 and offers the rest. After the first *Add* it stays, until the user selects something else. A group with content that the user selects has no such list.
- [ ] `pkg:com.example.notify` in the patterns of a group suggests `package:com.example.notify`, and *Use it* places the package. `com.example.notify` and `foo:com.example.notify` are named as wrong without a suggestion.
- [ ] *Save* with a wrong line in a field names the group and the line, and the file does not have it.

## Hierarchy

- **Parent:** [[FR-149-shape-the-architecture-in-edit-mode]]
- **Children:** none.
