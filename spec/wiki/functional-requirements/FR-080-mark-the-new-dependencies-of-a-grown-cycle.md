---
id: FR-080
type: functional-requirement
title: "Mark the new dependencies of a grown cycle"
status: review
created: 2026-12-06
updated: 2026-12-22
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-059-diff-two-scans-or-branches]]", "[[ISS-034-should-new-edges-inside-an-accepted-cycle-fail-a-check]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-044-let-ai-agents-query-and-check-the-architecture]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 6
goal: []
delivery: implemented
delivery-checked: "2026-12-22T19:30:00Z"
---

# Mark the new dependencies of a grown cycle

## Rationale

A change that grows a cycle gives it a new fingerprint. The report lists every dependency of the cycle, and an agent cannot tell which ones its change added (`docs/agents.md`). A baseline holds only fingerprints, so it cannot tell.

## Requirement

`check --before <model>` marks each dependency of a `no-cycles` violation that the earlier model did not have: `"new": true` or `false` on each of its refs in the JSON report, `new` in the text. A dependency is the same when its two elements, named as in fingerprints ([[DT-018-fingerprint]]), and its kind are. Its lines do not count.

## Acceptance criteria

- [ ] On the fixture, after `OrderService.place` starts to call `InMemoryOrderRepository.save`, only the refs at `OrderService.java:21` are marked new.

## Hierarchy

- **Parent:** [[FR-044-let-ai-agents-query-and-check-the-architecture]]
- **Children:** none.
