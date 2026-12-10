---
id: FR-085
type: functional-requirement
title: "Propose a draft architecture file"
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
order: 1
goal: []
delivery:
delivery-checked:
---

# Propose a draft architecture file

## Rationale

An empty file is the hardest start. The levelization already shows an order the code follows.

## Requirement

`depviewer init` scans the project and writes a draft `architecture.json`: one group per module when there are several, else one group per package one level below the longest package prefix all code shares, in levelized order, a `layers` rule over them and `no-cycles`.

## Acceptance criteria

- [ ] On the fixture, `init` writes groups for the packages below `com.example`, and `check` reads the file without exit code 2.

## Hierarchy

- **Parent:** [[FR-084-start-and-maintain-the-architecture-file-easily]]
- **Children:** none.

> [!note] Open points
> The order of packages that share a cycle, and whether `init` may overwrite an existing file.
