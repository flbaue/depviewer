---
id: FR-133
type: functional-requirement
title: Show a plain tree with captioned arcs
status: draft
created: 2026-12-22
updated: 2026-12-23
sources: ["[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-013-explore-the-dependency-structure]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order: 21
goal: []
delivery: implemented
delivery-checked: "2026-12-23T14:21:26Z"
---

# Show a plain tree with captioned arcs

## Rationale

Blue depth bands, a repeated module row and icons on every member compete with the arcs, which are what the reader came for.

## Requirement

Arcs and tree look like this:

- Downward arcs are grey on the left, upward arcs blue on the right. Captions above the arcs name the sides and the colours, red included. They replace the legend in the panel.
- Rows are plain. A coloured rail at the left edge shows each group and its nesting, and a group's own row has a light tint of its colour. A dotted line leads from a name to its anchor.
- Icons differ by shape: a folder for packages, a page with the language letters for files ([[FR-068-show-the-kind-and-language-of-every-row]]), a circle with a letter for types. Members have none. The brackets after a name mark a method.
- With one module, groups leave out its row. It stays once, for the code without a group and in views without groups. Code without a group stands under a row "Not in a group".
- Names take at most 45 % of the width of the tree. Below 700 pixels they take what the arcs and their labels leave. A longer signature becomes `name(…)`, any other long name loses its middle. The full name shows on hover, on keyboard focus, in the details and to a screen reader.
- While scrolling, the group (of nested groups the innermost) and the file of the topmost row stay visible at the top. Clicking one scrolls to its row. They never cover the row with the keyboard focus, and a screen reader and the Tab key skip them.
- The help in the panel is folded. The guide ([[FR-094-guide-first-time-users-in-the-viewer]]) names the new colours and has a button **New group**.

Until [[FR-140-switch-the-viewer-between-rules-and-cycles]] is delivered, red keeps the meaning of [[FR-016-highlight-cycles]].

## Acceptance criteria

- [ ] No group of the view "Layers" contains a row `fixture`.
- [ ] At Files the icon of `Order.java` shows "J" and that of `Channel.kt` "K". At Members no member has an icon.
- [ ] At Members, with a row inside `Order.java` at the top of the tree, the rows Domain and `Order.java` stay visible above it, and no other row. Core does not.
- [ ] In a copy with a file name of 77 characters and a method signature of 90, at Files and at Members, the tree does not scroll sideways at 1440, 1200, 1024, 700, 390 and 320 pixels. From 700 pixels on, no name reaches beyond 45 % of the tree. Hovering that file or moving the keyboard focus to it shows its full name.

## Hierarchy

- **Parent:** [[FR-013-explore-the-dependency-structure]]
- **Children:** none.
