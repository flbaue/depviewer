---
id: FR-018
type: functional-requirement
title: Find elements by name
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-010-viewer-reference]]", "[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-013-explore-the-dependency-structure]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order: 5
goal: []
delivery: implemented
delivery-checked: "2026-12-22T19:30:00Z"
---

# Find elements by name

## Rationale

Large trees need search.

## Requirement

*Find…* highlights matching rows. Enter and Shift+Enter jump to the next and previous match and expand the tree as needed. Esc clears the selection. [[FR-136-step-through-search-matches-without-selecting-them]] replaces the selecting of matches.

## Acceptance criteria

- [ ] Typing `Repository` and Enter expands the tree to the first row whose name matches and scrolls to it: `InMemoryOrderRepository.java` when the fixture is open at Packages.

## Hierarchy

- **Parent:** [[FR-013-explore-the-dependency-structure]]
- **Children:** none.
