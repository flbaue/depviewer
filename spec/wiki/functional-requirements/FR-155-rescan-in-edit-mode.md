---
id: FR-155
type: functional-requirement
title: Rescan in edit mode
status: draft
created: 2026-12-23
updated: 2027-01-01
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]", "[[SRC-079-chat-the-differences-between-m13-and-its-design]]"]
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
delivery-checked: 2027-01-02T01:40:03+00:00
---

# Rescan in edit mode

## Rationale

While an agent or the user moves code, the picture must follow without losing the draft.

## Requirement

*Rescan* scans the folders again with the same options and keeps the draft, the undo steps, the open rows and the selection where their elements still exist. depviewer does not watch the files, because a scan can take long. The app shows that a scan runs and stays usable.

When the scan fails, the app shows the message and keeps the last model. Afterwards it says how many violations appeared and went away. When the scan skipped code, the bar and the result say that first, before any numbers, because violations can then be missing ([[SRC-079-chat-the-differences-between-m13-and-its-design]]). When the architecture file changed too, the app says so and offers the choices of [[FR-153-save-the-draft-to-the-architecture-file]]. An assignment whose element is gone stays in the draft and is listed.

## Acceptance criteria

- [ ] After a file moves to another package on disk, *Rescan* shows it there, and an unsaved group is still in the draft.
- [ ] After a rescan that fails, the previous tree and the draft are still shown, with the message of the scan.
- [ ] After an outside change of the architecture file, *Rescan* names it and does not change the draft by itself.
- [ ] After a rescan that skipped code, the bar says so, also while something else is open in the panel. It gives the numbers only when a violation appeared or went away, and never says that none did.

## Hierarchy

- **Parent:** [[FR-149-shape-the-architecture-in-edit-mode]]
- **Children:** none.
