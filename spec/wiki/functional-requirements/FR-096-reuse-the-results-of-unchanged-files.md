---
id: FR-096
type: functional-requirement
title: "Reuse the results of unchanged files"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-095-keep-the-scan-loop-short]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: unscheduled
lane: backbone
order: 1
goal: []
delivery:
delivery-checked:
---

# Reuse the results of unchanged files

## Rationale

Most changes touch a few files, but the scan reads them all.

## Requirement

A scan reuses the results of a previous scan for files that did not change and do not depend on a changed file, and the model equals that of a full scan.

## Acceptance criteria

- [ ] After one changed file in the fixture, the model equals a full scan apart from `generated`.

## Hierarchy

- **Parent:** [[FR-095-keep-the-scan-loop-short]]
- **Children:** none.
