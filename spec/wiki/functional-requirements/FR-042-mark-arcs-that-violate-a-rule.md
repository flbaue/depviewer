---
id: FR-042
type: functional-requirement
title: Mark arcs that violate a rule
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-066-chat-redesign-of-the-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-040-show-rule-violations-in-the-viewer]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order: 2
goal: []
delivery: implemented
delivery-checked: "2026-11-28T20:24:47Z"
---

# Mark arcs that violate a rule

## Rationale

A downward arc can still break a rule, such as `allow-only`.

## Requirement

An arc's details list its violations with rule, severity and exactness. An arc carrying an error-severity violation is drawn as a violation even if it points downward. [[FR-141-label-the-arcs-and-rows-that-break-rules]] replaces how such an arc is drawn.

## Acceptance criteria

- [ ] The arc `Order` → `PriceCalculator` lists `layering`, error, exact.

## Hierarchy

- **Parent:** [[FR-040-show-rule-violations-in-the-viewer]]
- **Children:** none.
