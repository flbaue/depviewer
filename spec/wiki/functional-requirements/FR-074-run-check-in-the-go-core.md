---
id: FR-074
type: functional-requirement
title: "Run check in the Go core"
status: draft
created: 2026-11-28
updated: 2026-12-03
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-043-chat-the-go-core-writes-the-same-data-not-the-same-bytes]]"]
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

- [ ] Every `check` case of `scripts/check.sh` (on `test/fixture`, in `build/rules/` and in `build/arch/`, with baselines and invalid architecture files) gives the same JSON report data and exit code from both cores, and a text report that names the same violations. The wording and layout of the text report may differ ([[FR-071-ship-the-scanner-core-as-one-go-binary]]).
- [ ] The Go core accepts every baseline the Java core writes in `scripts/check.sh`, and `--update-baseline` writes files with the same data from both cores.
- [ ] `check --out x.html` gives the same HTML from both cores, with the embedded JSON compared as data ([[FR-071-ship-the-scanner-core-as-one-go-binary]]).
- [ ] `check --model <saved model> --rules test/fixture-architecture.json` runs with no JDK, Node or Dart on the `PATH`.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
