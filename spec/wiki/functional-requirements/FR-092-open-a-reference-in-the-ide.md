---
id: FR-092
type: functional-requirement
title: "Open a reference in the IDE"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-088-explore-and-share-the-picture-beyond-the-tree]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Could
release: m8-explore-and-share
lane: backbone
order: 4
goal: []
delivery:
delivery-checked:
---

# Open a reference in the IDE

## Rationale

The viewer shows `file:line`, but the user has to find the place in the editor by hand.

## Requirement

A reference links to the file and line in an IDE the user chooses (for example VS Code or IntelliJ IDEA). The viewer asks once for the local project folder and stores it in the browser per title, so the model holds no local path.

## Acceptance criteria

- [ ] With VS Code chosen, the link of `Order.java:25` in the fixture opens that line.

## Hierarchy

- **Parent:** [[FR-088-explore-and-share-the-picture-beyond-the-tree]]
- **Children:** none.
