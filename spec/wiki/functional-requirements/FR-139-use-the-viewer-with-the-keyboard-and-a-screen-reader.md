---
id: FR-139
type: functional-requirement
title: Use the viewer with the keyboard and a screen reader
status: draft
created: 2026-12-22
updated: 2026-12-22
sources: ["[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-013-explore-the-dependency-structure]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order: 25
goal: []
delivery:
delivery-checked:
---

# Use the viewer with the keyboard and a screen reader

## Rationale

The rows cannot be reached with the keyboard, and the viewer has no ARIA roles or names.

## Requirement

The measures for contrast, zoom and high contrast mode are in [[QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen]].

- The tree is one tab stop, with arrow keys, Home, End, Enter and Esc. The references of an arc are reachable from the details of its row.
- Rows tell a screen reader their kind, level, open state, number of references and whether they are part of a cycle or a violation. Search results and changes of the panel are announced.
- When an entry of the panel leads to details, the focus moves to their heading. "Overview" and Esc bring it back to the entry, or to the heading of the list if no open part of the list holds it.
- The rows that stay visible while scrolling ([[FR-133-show-a-plain-tree-with-captioned-arcs]]) never cover the row with the focus. A screen reader and the Tab key skip them.
- The documentation describes the keyboard control and known limits.

## Acceptance criteria

- [ ] A user reaches the reference `Order.java:25` with the keyboard alone.
- [ ] The maintainer has done this and the assignment in [[FR-137-assign-code-to-a-group-from-the-details]] with VoiceOver before the last step of the redesign is released.

## Hierarchy

- **Parent:** [[FR-013-explore-the-dependency-structure]]
- **Children:** none.
