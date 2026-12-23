---
id: FR-023
type: functional-requirement
title: Assign code to groups
status: accepted
created: 2026-11-27
updated: 2026-12-23
sources: ["[[SRC-010-viewer-reference]]", "[[SRC-064-chat-group-types-in-the-viewer]]", "[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-021-draw-the-architecture-as-views-and-groups]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Must
lane: backbone
order: 2
goal: []
delivery: implemented
delivery-checked: "2026-12-23T17:28:22Z"
---

# Assign code to groups

## Rationale

Assigning by hand must be quick for packages and precise for single files.

## Requirement

Modules, packages and files are dragged onto a group row or the group is picked in the details panel. A package takes everything inside it and a more specific assignment wins. Types inherit their file’s group unless a more specific rule applies. Members follow their type. [[FR-132-group-types-independently-in-the-viewer]] extends manual assignment to types. Dropping on an ungrouped row moves an element back out. [[FR-137-assign-code-to-a-group-from-the-details]] adds "New group…" to the details.

## Acceptance criteria

- [ ] Assigning `com.example` to Core and `com.example.app` to Application puts `Main.java` into Application.

## Hierarchy

- **Parent:** [[FR-021-draw-the-architecture-as-views-and-groups]]
- **Children:** none.
