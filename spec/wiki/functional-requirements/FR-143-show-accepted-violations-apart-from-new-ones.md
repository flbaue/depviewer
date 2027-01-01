---
id: FR-143
type: functional-requirement
title: Show accepted violations apart from new ones
status: draft
created: 2026-12-22
updated: 2027-01-01
sources: ["[[SRC-066-chat-redesign-of-the-viewer]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-040-show-rule-violations-in-the-viewer]]"]
building-blocks: ["[[BB-013-viewer]]", "[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order: 31
goal: []
delivery: implemented
delivery-checked: "2027-01-01T06:19:24+00:00"
---

# Show accepted violations apart from new ones

## Rationale

`check --baseline … --out …` writes the viewer without saying which violations the baseline accepts, so old and new look alike.

## Requirement

With `--baseline`, the core marks each accepted violation in the viewer file ([[FR-039-accept-existing-violations-in-a-baseline]]). Like the other results of a scan, the mark goes into no export.

In the focus Rules, red means new. An accepted violation keeps the normal colour of its arc and gets no label. The panel lists it after the new ones. An arc that holds a new and an accepted violation is drawn by the new one.

## Acceptance criteria

- [ ] With `strict` on `layering`, without the rule `no-pkg-cycles` and with a baseline that accepts all violations but those of `Order.java:25`, the arc `Order.java` to `PriceCalculator.java` is the only red one, and the panel names 5 accepted pairs of files.
- [ ] An exported view holds no mark for accepted violations.

## Hierarchy

- **Parent:** [[FR-040-show-rule-violations-in-the-viewer]]
- **Children:** none.
