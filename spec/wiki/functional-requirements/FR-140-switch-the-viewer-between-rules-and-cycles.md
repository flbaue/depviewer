---
id: FR-140
type: functional-requirement
title: Switch the viewer between rules and cycles
status: draft
created: 2026-12-22
updated: 2026-12-26
sources: ["[[SRC-066-chat-redesign-of-the-viewer]]"]
related: ["[[ISS-059-later-viewer-requirements-do-not-fit-the-redesigned-viewer]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-040-show-rule-violations-in-the-viewer]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order: 28
goal: []
delivery: implemented
delivery-checked: "2026-12-26T16:04:57+00:00"
---

# Switch the viewer between rules and cycles

## Rationale

`Order.java:25` breaks three rules of the fixture, and the viewer draws it in the blue of an arc that breaks none.

## Requirement

A view with rules has a switch "Focus" with the values "Rules" and "Cycles" below the header, next to the captions of the arcs. It opens in "Rules". A view without rules always has the focus "Cycles" and shows no switch.

| | Rules | Cycles |
|---|---|---|
| Question | Where does the code break our rules? | What depends on each other in a circle? |
| Red | arcs that break a rule of severity `error` ([[FR-141-label-the-arcs-and-rows-that-break-rules]]) | upward arcs that close a cycle, with a label "Cycle" |
| Panel starts with | the broken rules ([[FR-142-work-through-the-broken-rules-in-the-panel]]) | the cycles, each with its members and its number of arcs up and down |

- In the focus Rules, a cycle that breaks no rule turns no arc red. The rows of every cycle say "in a cycle" in grey, which replaces the red bar of [[FR-016-highlight-cycles]].
- In the focus Cycles, arcs that break a rule get no mark. Selecting a cycle shows only its arcs and lists them by direction.
- The switch changes only what is shown, never the rules or what `check` reports. It resets the order to the one the focus starts with. That is Levelize until [[FR-144-order-the-groups-as-in-the-rules]] adds another.
- In both, the panel ends with how complete the scan is per language.

## Acceptance criteria

- [ ] The active values of depth and focus have the same fill and text colour.
- [ ] In the focus Cycles at Files, Domain stands above Service, the three arcs from `OrderService.java` to Domain are red and `Order.java` to `PriceCalculator.java` is grey.
- [ ] There the panel shows one cycle of the groups Domain and Service with 3 arcs up and 1 down. Selecting it lists these four arcs.
- [ ] Without an architecture file, at Files, the three upward arcs from `OrderService.java` into `com.example.domain` are red and no switch shows.
- [ ] At a width of 390 pixels, a caption of the arcs says "Broken rule" in the focus Rules and "Cycle" in the focus Cycles.

## Hierarchy

- **Parent:** [[FR-040-show-rule-violations-in-the-viewer]]
- **Children:** none.
