---
id: FR-082
type: functional-requirement
title: "Describe the architecture in a few lines"
status: review
created: 2026-12-06
updated: 2026-12-07
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-044-let-ai-agents-query-and-check-the-architecture]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: delivered
lane: backbone
order: 8
goal: []
delivery: implemented
delivery-checked: "2026-12-07T11:45:46Z"
---

# Describe the architecture in a few lines

## Rationale

An agent needs the intended architecture in its context before it changes code. The architecture file is JSON with patterns and is long to read.

## Requirement

`depviewer describe [--rules <file>] [--view <id>] [<project-dir>]` prints the groups, their order and the rules of the architecture file as short text. It reads `--rules`, else `architecture.json` in the project folder, as `check` finds it without `--model` ([[FR-036-provide-the-check-command-and-its-exit-codes]]). A project folder and `--rules` together exit 2. It needs no scan and exits 2 on invalid input ([[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]]).

## Acceptance criteria

- [ ] On the fixture with `test/fixture-architecture.json`, the text names every group, the layer order and the three rules in at most 30 lines.

## Hierarchy

- **Parent:** [[FR-044-let-ai-agents-query-and-check-the-architecture]]
- **Children:** none.
