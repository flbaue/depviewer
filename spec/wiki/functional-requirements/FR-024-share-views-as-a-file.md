---
id: FR-024
type: functional-requirement
title: Share views as a file
status: accepted
created: 2026-11-27
updated: 2026-12-06
sources: ["[[SRC-034-quick-start-guide]]", "[[SRC-010-viewer-reference]]", "[[SRC-008-usage-reference]]", "[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-087-edit-patterns-and-rules-in-the-viewer]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-021-draw-the-architecture-as-views-and-groups]]"]
building-blocks: ["[[BB-013-viewer]]", "[[BB-016-go-scanner-core]]"]
priority: Must
release: delivered
lane: backbone
order: 3
goal: []
delivery: implemented
delivery-checked: 2026-12-06T18:19:47+01:00
---

# Share views as a file

## Rationale

One agreed architecture must be visible to the whole team, not only in one browser.

## Requirement

Views are stored in the browser per project title. *⋯ › Export views* writes them as JSON in the format of [[CON-004-the-architecture-file-is-json-and-a-superset-of-the-views-format]], which can be imported again or embedded with `depviewer --views views.json …`.

When the browser already stores a view of the embedded file, its stored groups and manual assignments win. Views and groups new in the file are added, and `match`, `rules` and what the scanner resolved always come from the file ([[FR-041-show-pattern-assignments-as-by-pattern]]), until [[FR-087-edit-patterns-and-rules-in-the-viewer]].

## Acceptance criteria

- [ ] `test/fixture-views.json` embedded with `--views` shows the Layers view on first open in a fresh browser.
- [ ] A manual assignment stored in the browser stays after the embedded file assigns the same element to another group, and a group new in the file shows up.

## Hierarchy

- **Parent:** [[FR-021-draw-the-architecture-as-views-and-groups]]
- **Children:** none.
