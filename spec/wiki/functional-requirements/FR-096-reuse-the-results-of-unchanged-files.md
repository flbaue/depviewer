---
id: FR-096
type: functional-requirement
title: "Reuse the results of unchanged files"
status: draft
created: 2026-12-06
updated: 2026-12-22
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: ["[[ISS-070-what-can-a-scan-reuse-when-files-have-not-changed]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-095-keep-the-scan-loop-short]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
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

A scan reuses the results of a previous scan only where that cannot change the result, and the model equals that of a full scan.

## Acceptance criteria

- [ ] After a changed method body in `OrderService.java`, after a new Kotlin declaration and after a deleted file in a copy of the fixture, each model equals a full scan apart from `generated`.

## Hierarchy

- **Parent:** [[FR-095-keep-the-scan-loop-short]]
- **Children:** none.

> [!note] Open points
> Which files a change can affect: a new declaration changes how Kotlin and on-demand imports resolve in files with no edge to it.
