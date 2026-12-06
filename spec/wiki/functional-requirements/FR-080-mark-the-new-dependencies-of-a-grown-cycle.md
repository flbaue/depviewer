---
id: FR-080
type: functional-requirement
title: "Mark the new dependencies of a grown cycle"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-059-diff-two-scans-or-branches]]"]
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-044-let-ai-agents-query-and-check-the-architecture]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: m3-agent-interface
lane: backbone
order: 6
goal: []
delivery:
delivery-checked:
---

# Mark the new dependencies of a grown cycle

## Rationale

A change that grows a cycle gives it a new fingerprint. The report lists every dependency of the cycle, and an agent cannot tell which ones its change added (`docs/agents.md`). A baseline holds only fingerprints, so it cannot tell.

## Requirement

`check` with an earlier model marks each dependency of a `no-cycles` violation that the earlier state did not have.

## Acceptance criteria

- [ ] On the fixture, after `OrderService.place` starts to call `InMemoryOrderRepository.save`, only the refs at `OrderService.java:21` are marked new.

## Hierarchy

- **Parent:** [[FR-044-let-ai-agents-query-and-check-the-architecture]]
- **Children:** none.
