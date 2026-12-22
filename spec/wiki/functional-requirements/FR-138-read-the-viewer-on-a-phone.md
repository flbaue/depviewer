---
id: FR-138
type: functional-requirement
title: Read the viewer on a phone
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
order: 24
goal: []
delivery:
delivery-checked:
---

# Read the viewer on a phone

## Rationale

On a phone the tree, the arcs and the controls compete for the same few pixels.

## Requirement

Below a width of 700 pixels the viewer is made for reading.

- A view with groups opens at the depth Groups. Without groups it opens at Packages.
- Rows and controls are 44 pixels high.
- The "+" for a new group stays in the header. The buttons on a group's row move to the details panel, and code is assigned there ([[FR-137-assign-code-to-a-group-from-the-details]]).
- Below a width of 360 pixels the captions of the arcs stand in a row of their own.

## Acceptance criteria

- [ ] At a width of 390 pixels, the view "Layers" opens at Groups, and its rows and header controls are at least 44 pixels high. `com.example.notify` can be put into a group there.
- [ ] With [[FR-140-switch-the-viewer-between-rules-and-cycles]], a caption says "Broken rule" there, and "Cycle" in the focus Cycles.

## Hierarchy

- **Parent:** [[FR-013-explore-the-dependency-structure]]
- **Children:** none.
