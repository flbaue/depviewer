---
id: FR-144
type: functional-requirement
title: Order the groups as in the rules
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
order: 32
goal: []
delivery: implemented
delivery-checked: "2026-12-23T17:28:22Z"
---

# Order the groups as in the rules

## Rationale

Levelize shows the actual order of the code. It puts Domain above Service in the fixture, so the allowed direction points upward.

## Requirement

A new order "As in the rules" sorts the groups of a view by its `layers` rule. The menu "Show" offers it only in the focus Rules of a view with such a rule, which starts with it. Everything else starts with Levelize.

- A parent group takes the place of its highest listed subgroup. Groups the rule does not list follow below the listed ones, levelized among themselves, above "Not in a group" and External.
- With several `layers` rules in a view, the first one counts. Inside a group, rows are levelized.
- A dependency from a lower to a higher layer then points upward, except in an order the tree cannot show, such as one that places another layer between two subgroups of Core. A dependency that skips a layer under `strict` points downward.

## Acceptance criteria

- [ ] At Files, the view "Layers" opens in "As in the rules": Application, Infrastructure, Core with Service above Domain, "Not in a group", External.
- [ ] One arc is red: `Order.java` to `PriceCalculator.java`. It points upward and its label names 3 rules. With the severity of all three set to `warning`, no arc is red and the same arc is labelled "3 warnings". Service and Domain say "in a cycle", and the arcs from Service to Domain are grey.
- [ ] After choosing Levelize in the menu "Show", the same single arc is red and the panel still counts one place.
- [ ] The focus Cycles does not offer "As in the rules". Switching to it and back to Rules gives the first picture again.
- [ ] With `strict` on `layering`, 6 arcs are red, and the panel lists 6 pairs of files under `layering`, 1 under `domain-pure` and 1 under `no-pkg-cycles`. From the first place, "Next" leads to `Main.java` to `OrderService.java` and says "2 of 6".
- [ ] In a copy without the call in `Order.java:25`, no arc is red and the panel says "No rule is broken".
- [ ] Selecting the open group Domain lists Service with `PriceCalculator.java` first, marked "Breaks 3 rules".
- [ ] With `strict` on `layering` and a baseline that accepts all violations but those of `Order.java:25`, exactly one arc is red.

## Hierarchy

- **Parent:** [[FR-040-show-rule-violations-in-the-viewer]]
- **Children:** none.
