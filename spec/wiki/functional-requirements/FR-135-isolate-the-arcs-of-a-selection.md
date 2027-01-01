---
id: FR-135
type: functional-requirement
title: Isolate the arcs of a selection
status: draft
created: 2026-12-22
updated: 2027-01-01
sources: ["[[SRC-066-chat-redesign-of-the-viewer]]", "[[SRC-079-chat-the-differences-between-m13-and-its-design]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-013-explore-the-dependency-structure]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order: 23
goal: []
delivery: implemented
delivery-checked: 2027-01-01T21:14:48+00:00
---

# Isolate the arcs of a selection

## Rationale

Today the other arcs fade to 7 % opacity, so they are neither readable nor gone.

## Requirement

- Hovering a row or an arc makes its arcs thicker and fades the others, which stay readable. Red arcs do not fade. Only the hovered row gets a tint.
- To an open row belong the arcs that enter or leave it, not those between two rows inside it.
- Selecting a row, an arc or a cycle hides the arcs that do not belong to it, and the panel says how many. An exception is a violation chosen in the list of changes ([[FR-158-review-changes-to-the-architecture-one-by-one]]), in a save conflict ([[FR-153-save-the-draft-to-the-architecture-file]]) or while accepting violations ([[FR-154-accept-violations-in-edit-mode]]): it fades the other arcs, so that the rest stays visible ([[SRC-079-chat-the-differences-between-m13-and-its-design]]). "Overview" and Esc show all again, wherever the keyboard focus is. Esc first closes an open menu.
- A selection survives a change of depth. For a row that is closed away, the nearest visible parent stands in. For an arc it is the arc that holds the same [[DT-027-place|place]], and of an arc with several places the first one. If both ends fall into one row, the overview shows until a finer depth shows the arc again. A cycle stays selected.
- Selecting an arc or a cycle scrolls the tree so that both ends are visible. If they do not fit, it shows the row where the dependency starts, and a button at the edge names the other end and leads to it.
- An entry under "References" opens both ends in the tree and selects the arc between them. The panel keeps the list, marks the entry and keeps the focus there.
- When an entry of the panel leads to details, the focus moves to their heading. "Overview" and Esc bring it back to the entry, or to the heading of the list if no open part of the list holds it.
- A selected group lists the groups it depends on and the groups that use it, each with its rows inside.

## Acceptance criteria

- [ ] On the view "Layers" at Files, selecting the row `Order.java` shows 10 arcs, and the panel says that 18 are hidden.
- [ ] Selecting the open group Domain shows 12 arcs, and the panel says that 16 are hidden. It lists Service.
- [ ] Selecting `Order.java`, then the depths Types, Packages and Files, shows the details of `Order.java`, `com.example.domain` and `Order.java`.
- [ ] Selecting the reference `Order.java:25` in the details opens `total()` and `gross(double)` and selects the arc between them. The list and the focus stay.

## Hierarchy

- **Parent:** [[FR-013-explore-the-dependency-structure]]
- **Children:** none.
