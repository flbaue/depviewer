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
stereotype: prose
level: requirement
parent: ["[[FR-084-start-and-maintain-the-architecture-file-easily]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: m6-easy-start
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

depviewer publishes JSON Schemas for the architecture file and for the JSON reports of `check` and `query`. The schema of the architecture file allows unknown fields, which [[FR-026-read-the-architecture-file]] ignores and keeps.

## Acceptance criteria

- [ ] `test/fixture-architecture.json` validates against the schema, and a file with an unknown rule kind does not.
- [ ] The reports of `check` and `query` on the fixture validate against their schemas.

## Hierarchy

- **Parent:** [[FR-084-start-and-maintain-the-architecture-file-easily]]
- **Children:** none.

> [!note] Open points
> A schema validator in the checks is new tooling and needs the maintainer ([[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]).
