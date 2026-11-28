---
id: FR-074
type: functional-requirement
title: "Run check in the Go core"
status: draft
created: 2026-11-28
updated: 2026-11-28
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-071-ship-the-scanner-core-as-one-go-binary]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
release: unscheduled
lane: backbone
order: 18
goal: []
delivery:
delivery-checked:
---

# Run check in the Go core

## Rationale

Slice 3 of [[FR-071-ship-the-scanner-core-as-one-go-binary]]: `check` is what teams and agents run in CI ([[FR-035-run-the-check-from-the-command-line-and-in-ci]]).

## Requirement

`depviewer check` in the Go core checks the rules ([[FR-029-check-the-code-against-architecture-rules]]), writes the text and JSON reports ([[FR-037-report-violations-as-text]], [[FR-038-report-violations-as-versioned-json]]), honours a baseline ([[FR-039-accept-existing-violations-in-a-baseline]]) and sets the exit codes of [[FR-036-provide-the-check-command-and-its-exit-codes]], from a scan or a saved model ([[CON-007-checking-a-saved-model-needs-no-language-toolchain]]).

## Acceptance criteria

- [ ] Every rule case `scripts/check.sh` runs in `build/rules/` gives the same text report, JSON report and exit code from both cores.
- [ ] `check --model` on a saved model runs with no JDK, Node or Dart on the `PATH`.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
