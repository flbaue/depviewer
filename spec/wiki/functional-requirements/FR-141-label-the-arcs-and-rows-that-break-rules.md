---
id: FR-141
type: functional-requirement
title: Label the arcs and rows that break rules
status: draft
created: 2026-12-22
updated: 2026-12-23
sources: ["[[SRC-066-chat-redesign-of-the-viewer]]"]
related: ["[[ISS-059-later-viewer-requirements-do-not-fit-the-redesigned-viewer]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-040-show-rule-violations-in-the-viewer]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order: 29
goal: []
delivery: implemented
delivery-checked: "2027-01-02T18:39:01+00:00"
---

# Label the arcs and rows that break rules

## Rationale

Red alone does not say which rule is broken, and a violation outside the visible area goes unnoticed.

## Requirement

This replaces how [[FR-042-mark-arcs-that-violate-a-rule]] draws violations. It holds in the focus Rules.

- An arc that breaks a rule of severity `error` is red, thicker and labelled with the name of that rule, or with the number of `error` rules if there are several. The details also list the warnings.
- An arc that breaks only rules of severity `warning` keeps its colour and gets an outlined label such as "1 warning".
- A broken `no-cycles` rule reports every dependency of the cycle. Of these, only the arcs that point upward in the order the focus starts with count as breaking it. If none points upward, as with a package and its subpackage, all of them count, so no violation goes unseen. Choosing another order moves rows but changes no red arc, list or count, so such an arc can point downward ([[SRC-066-chat-redesign-of-the-viewer]]).
- One label stands for all red arcs of the same [[DT-027-place|place]]. With more than three labels, only hovered or selected arcs show theirs. Labels do not overlap.
- A group's row says how many places that start in it break rules, for example "3 broken". The innermost visible group counts. "Not in a group" counts too. A group with warnings only says "1 to check". Accepted violations do not count, and next to errors neither do warnings.
- A place that starts in two groups counts in both rows. A place inside one file is labelled on the file's row while the file is closed ([[SRC-066-chat-redesign-of-the-viewer]]).

## Acceptance criteria

- [ ] On the view "Layers" without the rule `no-pkg-cycles`, at Files, `Order.java` to `PriceCalculator.java` is red and its label names 2 rules. With the severity of both rules set to `warning`, no arc is red and the same arc is labelled "2 warnings".
- [ ] There, with `strict` on `layering`, 6 arcs are red. The rows Application, Infrastructure and Domain say "3 broken", "2 broken" and "1 broken".
- [ ] There, selecting `Main.java` shows 3 red arcs with the label "layering" that do not overlap.
- [ ] `Orders.kt` holds `OrderService` in Application and `Repository` in Infrastructure, and a rule forbids the call from the first to the second. At Files the row `Orders.kt` carries the label, and at Types the arc is red.
- [ ] Without the rule `no-pkg-cycles`, at widths of 700, 860 and 1024 pixels, the label "Breaks 2 rules" is fully visible.
- [ ] Without the rule `no-pkg-cycles`, in a copy with a file name of 77 characters and a method signature of 90, at Files and at Members, the label of the red arc is fully inside the tree at 1440, 1200, 1024, 700, 390 and 320 pixels.

## Hierarchy

- **Parent:** [[FR-040-show-rule-violations-in-the-viewer]]
- **Children:** none.
