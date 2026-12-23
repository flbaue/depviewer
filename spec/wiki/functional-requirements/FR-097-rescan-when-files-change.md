---
id: FR-097
type: functional-requirement
title: "Rescan when files change"
status: draft
created: 2026-12-06
updated: 2026-12-23
sources: ["[[SRC-050-chat-strategic-product-review]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-095-keep-the-scan-loop-short]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 2
goal: []
delivery:
delivery-checked:
---

# Rescan when files change

## Rationale

Scanning by hand after each change is easy to forget.

## Requirement

`--watch` rescans when a source file changes and rewrites the output file. `--watch` runs no server: the output stays one file. The server of [[FR-150-open-a-project-in-edit-mode]] does not watch files.

## Acceptance criteria

- [ ] With `--watch` on a copy of the fixture, a changed file shows in the rewritten output.

## Hierarchy

- **Parent:** [[FR-095-keep-the-scan-loop-short]]
- **Children:** none.
