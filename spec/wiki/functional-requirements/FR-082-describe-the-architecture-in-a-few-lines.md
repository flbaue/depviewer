---
id: FR-082
type: functional-requirement
title: "Describe the architecture in a few lines"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-047-serve-scan-query-and-check-over-mcp]]"]
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-044-let-ai-agents-query-and-check-the-architecture]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: unscheduled
lane: backbone
order: 3
goal: []
delivery:
delivery-checked:
---

# Describe the architecture in a few lines

## Rationale

An agent needs the intended architecture in its context before it changes code. The architecture file is JSON with patterns and is long to read.

## Requirement

`depviewer describe` prints the groups, their order and the rules of the architecture file as short text, and with `--format json` as data.

## Acceptance criteria

- [ ] On the fixture with `test/fixture-architecture.json`, the text names every group, the layer order and the three rules in at most 30 lines.

## Hierarchy

- **Parent:** [[FR-044-let-ai-agents-query-and-check-the-architecture]]
- **Children:** none.
