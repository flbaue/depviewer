---
id: FR-134
type: functional-requirement
title: Choose view, depth and order in one header
status: draft
created: 2026-12-22
updated: 2027-01-02
sources: ["[[SRC-066-chat-redesign-of-the-viewer]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]", "[[SRC-079-chat-the-differences-between-m13-and-its-design]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-013-explore-the-dependency-structure]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order: 22
goal: []
delivery: implemented
delivery-checked: "2027-01-01T06:19:24+00:00"
---

# Choose view, depth and order in one header

## Rationale

The controls take several rows, and on a narrow window they are cut off.

## Requirement

On a desktop the header is one row: view, depth, a menu "Show" with the order and the toggles, search and, in [[DT-032-edit-mode]], **New group**. The viewer has *Open…* there instead ([[FR-156-make-the-viewer-read-only]], [[SRC-079-chat-the-differences-between-m13-and-its-design]]).

- The depths are Groups, Packages, Files, Types and Members. "Groups" is new and shows only the groups and the arcs between them.
- The active value of the depth is filled. The switch of [[FR-140-switch-the-viewer-between-rules-and-cycles]] looks the same.
- **New group** replaces **+ Group** ([[FR-022-create-views-and-nested-groups]]). It is quiet and stands out only while the guide shows.
- Below a width of 1200 pixels the details panel stands under the tree and **New group** shrinks to a "+" that keeps its name for screen readers. No other label, caption or menu is cut off.
- The orders of [[FR-015-levelize-and-sort-siblings]] (*Levelize*, *A–Z*, *Lines* and *Elements*) and the lines between levels stay ([[SRC-066-chat-redesign-of-the-viewer]]).

## Acceptance criteria

- [ ] At the depth Groups, the view "Layers" shows its groups and the arcs between them, and no package.
- [ ] At widths of 700, 860 and 1024 pixels, the page and the tree do not scroll sideways, and the captions and the menu "Show" are fully visible.
- [ ] After opening "Show", Esc closes it and the focus is on its button.

## Hierarchy

- **Parent:** [[FR-013-explore-the-dependency-structure]]
- **Children:** none.
