---
id: BB-014
type: building-block
title: Query commands
status: accepted
created: 2026-11-27
updated: 2026-12-06
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]"]
related: []
tags: [building-block]
parent: "[[BB-016-go-scanner-core]]"
drivers: ["[[FR-045-query-dependents-dependencies-paths-and-cycles]]", "[[GOAL-003-ai-agents-check-and-explain-their-own-changes]]"]
decisions: []
uses: []
location: internal/query/, internal/cli/query.go
state: current
superseded-by:
---

# Query commands

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

CLI command `depviewer query` with `dependents`, `dependencies`, `path` and `cycles` on a scan or saved model, as text or JSON for agents. `internal/query` selects, groups by level, searches the path and writes the answer; `internal/cli/query.go` reads the command line and loads the model as `check` does.

## Interfaces

- **Provides:** [[FR-045-query-dependents-dependencies-paths-and-cycles]].
- **Needs:** the model and the selectors and cycles of its parent [[BB-016-go-scanner-core]] (`internal/arch`: `Parse`, `Graph` and the cycle search of the `no-cycles` rule).
