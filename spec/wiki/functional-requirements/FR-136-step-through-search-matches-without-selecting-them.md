---
id: FR-136
type: functional-requirement
title: Step through search matches without selecting them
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
order: 24
goal: []
delivery: implemented
delivery-checked: "2026-12-23T16:46:13Z"
---

# Step through search matches without selecting them

## Rationale

Stepping through matches selects each one, which would now hide the other arcs ([[FR-135-isolate-the-arcs-of-a-selection]]).

## Requirement

This changes [[FR-018-find-elements-by-name]]. Search still finds names at every depth.

- Search highlights the matches at the depth shown. A closed row says how many matches are inside it.
- The field shows the number of matches, or "2 of 7" while stepping. Enter and Shift+Enter open the next and the previous match, mark it and scroll to it. They do not select it, and an earlier selection stays.
- The Tab key then enters the tree at the match.
- Clearing the search closes what it opened.

## Acceptance criteria

- [ ] On the view "Layers" at Files, searching "total" finds 2 matches and opens no row. Enter and Enter again open `total()` and `totals(List<Order>)`, in the order of the tree, and the field says "1 of 2", then "2 of 2". After clearing the search, the tree is as before. No row is selected and no arc hidden meanwhile.

## Hierarchy

- **Parent:** [[FR-013-explore-the-dependency-structure]]
- **Children:** none.
