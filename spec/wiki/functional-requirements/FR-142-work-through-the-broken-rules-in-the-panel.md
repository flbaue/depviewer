---
id: FR-142
type: functional-requirement
title: Work through the broken rules in the panel
status: draft
created: 2026-12-22
updated: 2026-12-23
sources: ["[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-040-show-rule-violations-in-the-viewer]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order: 30
goal: []
delivery: implemented
delivery-checked: "2026-12-23T17:23:18Z"
---

# Work through the broken rules in the panel

## Rationale

The panel starts with the legend and help and does not say that rules are broken.

## Requirement

In the focus Rules without a selection, the panel starts with the broken rules, then the code in no group. It counts each [[DT-027-place|place]] once.

- **No violation.** It says "No rule is broken" and lists the rules checked. If the scan is incomplete, it says that a violation could be missing.
- **One place.** It names the place, its line and the rules it breaks.
- **Several places.** It gives their number and groups them by rule, each with its number. The first rule is open. A rule with more than 20 entries shows 20 and a button for all.
- **Only warnings.** The title says so, for example "One place has three warnings". The card is not red.
- **Code in no group.** A violation of `no-ungrouped` names an element and is no place. Selecting it selects its row. The title counts it separately.
- **Accepted violations** come after the new ones, with their number ([[FR-143-show-accepted-violations-apart-from-new-ones]]).
- **Groups changed since the scan.** Once an element's group differs from the scanned one, the panel says that the rules were checked with the old groups. The scan's violations stay, and "No rule is broken" does not show. The note goes when the groups match again ([[SRC-066-chat-redesign-of-the-viewer]]).

The details of a violation say for each rule whether it is **exact** or **by name**, as today ([[DT-024-exact]], [[SRC-066-chat-redesign-of-the-viewer]]). They have buttons for the previous and the next place and say "2 of 6". They step through all new places once: errors before warnings, then places that break more rules, then the order of the tree as the focus starts with it, so choosing another order changes no list. Accepted places have a round of their own. The list keeps its open rules, scroll position and focus when a user comes back. The buttons keep the focus, and a screen reader hears the new title.

The lists of a selected row show the dependencies that break a rule first, with the rule. Accepted ones are marked in grey.

## Acceptance criteria

- [ ] On the view "Layers" without `no-pkg-cycles`, the panel shows `Order.java` to `PriceCalculator.java` first, with `Order.java:25` and the 2 rules, each marked "exact". At Members, selecting it scrolls the tree to `total()` and `gross(double)`.
- [ ] There, with `strict` on `layering`, the panel lists 6 pairs of files under `layering` and 1 under `domain-pure`. From the first place, "Next" says "2 of 6".
- [ ] There, closing `layering`, opening `domain-pure`, selecting its entry and pressing "Overview" shows the list as it was left, with the focus on that entry.
- [ ] In a copy without the call in `Order.java:25` and without `no-pkg-cycles`, the panel says "No rule is broken". After moving `com.example.notify` to Service it says instead that the groups changed since the scan. Undoing the move brings the first text back.
- [ ] After selecting a violation in the panel, Esc shows all arcs again.
- [ ] With `strict` on `layering` and without `no-pkg-cycles`, the panel of the selected `Main.java` lists `OrderService.java`, `Order.java` and `Status.java` first, each with "Breaks layering".

## Hierarchy

- **Parent:** [[FR-040-show-rule-violations-in-the-viewer]]
- **Children:** none.
