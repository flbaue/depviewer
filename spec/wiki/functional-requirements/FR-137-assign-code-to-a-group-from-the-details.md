---
id: FR-137
type: functional-requirement
title: Assign code to a group from the details
status: draft
created: 2026-12-22
updated: 2026-12-23
sources: ["[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-021-draw-the-architecture-as-views-and-groups]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order: 25
goal: []
delivery: implemented
delivery-checked: "2026-12-23T16:48:33Z"
---

# Assign code to a group from the details

## Rationale

Dragging needs a mouse, and today the group choice is not always offered.

## Requirement

This extends [[FR-023-assign-code-to-groups]]. The details of a module, package or file always offer its group, with every group of the view, "Not in a group" (today "(none)") and "New group…". Types get the choice with [[FR-132-group-types-independently-in-the-viewer]]. A member follows its type and has no choice.

Everything that can be dragged can also be assigned in the details panel. The labels of [[FR-041-show-pattern-assignments-as-by-pattern]] stay.

## Acceptance criteria

- [ ] With the keyboard alone, a user assigns `com.example.notify` to a new group and then to Service. After naming the group, the focus is on its row.

## Hierarchy

- **Parent:** [[FR-021-draw-the-architecture-as-views-and-groups]]
- **Children:** none.
