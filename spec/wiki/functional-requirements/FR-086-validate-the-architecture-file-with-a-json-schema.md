---
id: FR-086
type: functional-requirement
title: "Validate the architecture file with a JSON Schema"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-084-start-and-maintain-the-architecture-file-easily]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: unscheduled
lane: backbone
order: 2
goal: []
delivery:
delivery-checked:
---

# Validate the architecture file with a JSON Schema

## Rationale

Without a schema, editors offer no completion or validation, and mistakes show only when `check` runs.

## Requirement

depviewer publishes JSON Schemas for the architecture file and for the JSON reports of `check` and `query`.

## Acceptance criteria

- [ ] `test/fixture-architecture.json` validates against the schema, and a file with an unknown rule kind does not.

## Hierarchy

- **Parent:** [[FR-084-start-and-maintain-the-architecture-file-easily]]
- **Children:** none.
