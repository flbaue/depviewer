---
id: FR-095
type: functional-requirement
title: "Keep the scan loop short"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: []
tags: [functional-requirement]
notation: prose
level: feature
parent: []
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: unscheduled
lane: backbone
order: 17
goal: ["[[GOAL-003-ai-agents-check-and-explain-their-own-changes]]"]
delivery:
delivery-checked:
---

# Keep the scan loop short

## Rationale

Agents and developers scan again after every change, and every scan is a full scan.

## Requirement

depviewer reuses what did not change, rescans on its own when files change, and cleans up after itself.

## Hierarchy

- **Parent:** none.
- **Children:** see `parent:` backlinks.
