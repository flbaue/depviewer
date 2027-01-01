---
id: FR-022
type: functional-requirement
title: Create views and nested groups
status: review
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-010-viewer-reference]]", "[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-066-chat-redesign-of-the-viewer]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-021-draw-the-architecture-as-views-and-groups]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Must
lane: backbone
order: 1
goal: []
delivery: implemented
delivery-checked: "2027-01-01T06:16:39+00:00"
---

# Create views and nested groups

## Rationale

Layers often have sublayers, such as Service and Domain inside Core.

## Requirement

This works in [[DT-032-edit-mode]] only ([[FR-156-make-the-viewer-read-only]]). *+ Group* creates a group, and a view if none is selected. *+ Sub* creates a nested group, as does dragging a group onto another or picking a parent in its details. The *⋯* menu creates, duplicates, renames, deletes, exports and imports views. *Only groups* hides unassigned code. [[FR-134-choose-view-depth-and-order-in-one-header]] renames *+ Group* to **New group**.

## Acceptance criteria

- [ ] A hand-edited file with a parent loop loads, and both groups become top-level groups.

## Hierarchy

- **Parent:** [[FR-021-draw-the-architecture-as-views-and-groups]]
- **Children:** none.
