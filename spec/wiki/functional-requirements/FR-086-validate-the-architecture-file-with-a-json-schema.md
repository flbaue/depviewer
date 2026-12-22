---
id: FR-086
type: functional-requirement
title: "Validate the architecture file with a JSON Schema"
status: draft
created: 2026-12-06
updated: 2026-12-22
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-084-start-and-maintain-the-architecture-file-easily]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 2
goal: []
delivery: implemented
delivery-checked: "2026-12-22T21:22:57Z"
---

# Validate the architecture file with a JSON Schema

## Rationale

Without a schema, editors offer no completion or validation, and mistakes show only when `check` runs.

## Requirement

depviewer publishes JSON Schemas for the architecture file and for the JSON reports of `check` and `query` as files in the folder `schema/` of its repository, which editors load from their GitHub address. The schema of the architecture file allows unknown fields, which [[FR-026-read-the-architecture-file]] ignores and keeps.

## Acceptance criteria

- [ ] `test/fixture-architecture.json` validates against the schema, and a file with an unknown rule kind does not.
- [ ] The reports of `check` and `query` on the fixture validate against their schemas.

## Hierarchy

- **Parent:** [[FR-084-start-and-maintain-the-architecture-file-easily]]
- **Children:** none.

> [!note] Decided with the plan
> On 2026-12-22 the maintainer approved ajv as the validator of the checks ([[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]) and files in the repository instead of a command that prints the schemas.
