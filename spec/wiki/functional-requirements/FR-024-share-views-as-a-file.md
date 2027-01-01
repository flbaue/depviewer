---
id: FR-024
type: functional-requirement
title: Share views as a file
status: deprecated
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-034-quick-start-guide]]", "[[SRC-010-viewer-reference]]", "[[SRC-008-usage-reference]]", "[[SRC-050-chat-strategic-product-review]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[FR-087-edit-patterns-in-the-viewer]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-021-draw-the-architecture-as-views-and-groups]]"]
building-blocks: ["[[BB-013-viewer]]", "[[BB-016-go-scanner-core]]"]
priority: Must
lane: backbone
order: 3
goal: []
delivery: removed
delivery-checked: "2027-01-01T06:16:39+00:00"
---

# Share views as a file

> Replaced by [[FR-156-make-the-viewer-read-only]]. Views live in the [[DT-014-architecture-file]]: [[DT-032-edit-mode]] saves them there ([[FR-153-save-the-draft-to-the-architecture-file]]) and every scan shows them ([[FR-157-show-the-architecture-on-every-scan]]).

## Rationale

One agreed architecture must be visible to the whole team, not only in one browser.

## Requirement

Views are stored in the browser per project title. *⋯ › Export views* writes them as JSON in the format of [[CON-004-the-architecture-file-is-json-and-a-superset-of-the-views-format]], which can be imported again or embedded with `depviewer --rules views.json …`.

When the browser already stores a view of the embedded file, its stored groups and manual assignments win. Views and groups new in the file are added, and `rules` and what the scanner resolved always come from the file ([[FR-041-show-pattern-assignments-as-by-pattern]]). So does `match`, unless the user edited it here ([[FR-087-edit-patterns-in-the-viewer]]).

## Acceptance criteria

- [ ] `test/fixture-views.json` embedded with `--rules` shows the Layers view on first open in a fresh browser.
- [ ] A manual assignment stored in the browser stays after the embedded file assigns the same element to another group, and a group new in the file shows up.

## Hierarchy

- **Parent:** [[FR-021-draw-the-architecture-as-views-and-groups]]
- **Children:** none.
