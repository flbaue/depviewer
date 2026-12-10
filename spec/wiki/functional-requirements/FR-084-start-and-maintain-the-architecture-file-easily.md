---
id: FR-084
type: functional-requirement
title: "Start and maintain the architecture file easily"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: feature
parent: []
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Could
release: m6-easy-start
lane: backbone
order: 16
goal: ["[[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]"]
delivery:
delivery-checked:
---

# Start and maintain the architecture file easily

## Rationale

Teams write `architecture.json` by hand, without help in the editor, and the viewer can only drag views, not change patterns or rules.

## Requirement

depviewer proposes a first architecture file, editors can validate it, and the viewer can edit its patterns and rules.

## Hierarchy

- **Parent:** none.
- **Children:** see `parent:` backlinks.
