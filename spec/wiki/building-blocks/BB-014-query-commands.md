---
id: BB-014
type: building-block
title: Query commands
status: review
created: 2026-11-27
updated: 2026-12-25
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]"]
related: ["[[ISS-183-the-text-answers-of-query-do-not-say-that-code-was-skipped]]"]
tags: [building-block]
parent: "[[BB-016-go-scanner-core]]"
drivers: ["[[FR-045-query-dependents-dependencies-paths-and-cycles]]", "[[FR-081-ask-whether-a-dependency-is-allowed]]", "[[GOAL-003-ai-agents-check-and-explain-their-own-changes]]"]
decisions: []
uses: ["[[BB-016-go-scanner-core]]"]
location: internal/query/, internal/cli/query.go
state: current
superseded-by:
---

# Query commands

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

CLI command `depviewer query` with `dependents`, `dependencies`, `path`, `cycles` and `allowed` on a scan or saved model, as text or JSON for agents. `internal/query` selects, groups by level, searches the path, asks the rules of the architecture file about a planned dependency and writes the answer; `internal/cli/query.go` reads the command line and loads the model as `check` does.

## Interfaces

- **Provides:** [[FR-045-query-dependents-dependencies-paths-and-cycles]], [[FR-081-ask-whether-a-dependency-is-allowed]].
- **Needs:** the model and the selectors and cycles of its parent [[BB-016-go-scanner-core]] (`internal/arch`: `Parse`, `Graph`, the cycle search of the `no-cycles` rule, and `Planned`, the rules applied to a planned dependency).
