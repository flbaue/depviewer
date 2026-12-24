---
id: FR-036
type: functional-requirement
title: Provide the check command and its exit codes
status: review
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-045-chat-decisions-on-the-plan-and-the-reviews-of-fr-074]]"]
related: ["[[ISS-001-should-check-find-architecture-json-on-its-own]]", "[[ISS-004-should-name-based-violations-fail-the-build-by-default]]", "[[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]]", "[[FR-145-report-the-gaps-of-a-scan-in-check]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-035-run-the-check-from-the-command-line-and-in-ci]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Must
lane: backbone
order: 1
goal: []
delivery: implemented
delivery-checked: "2026-12-24T02:16:03+00:00"
---

# Provide the check command and its exit codes

## Rationale

CI and agents decide by exit code.

## Requirement

`./depviewer check [--rules <file>] [--view <id>] (<project-dir>... | --model deps.json) [--format text|json] [--out <file>] [--baseline <file>] [--update-baseline] [--fail-on error|warning|never] [--allow-incomplete|--require-complete]`. Without `--model` it scans first with the normal scan options. Without `--rules` it reads `architecture.json` from the first project directory. With `--model` and no `--rules`, or when that file is missing, it exits 2 ([[ISS-001-should-check-find-architecture-json-on-its-own]]). Without `--view` all views with rules are checked. Exit codes: 0 no failing violations, 1 failing violations, 2 invalid arguments, rules file or model, or a scan that skipped code ([[FR-145-report-the-gaps-of-a-scan-in-check]]). A model is invalid when a node lacks a string `n` or `k`, a parent comes after its child, an edge names a node that does not exist, a node has a `q` that is not a string, an entry of `edgeKinds` is not a string or appears twice, or a `file` node has a `path` that is not a non-empty string. `--fail-on` (default `error`) decides which severities fail. Name-based violations (`exact: false`) fail like exact ones, and a wrong one is accepted into the baseline ([[FR-039-accept-existing-violations-in-a-baseline]]) ([[ISS-004-should-name-based-violations-fail-the-build-by-default]]). `--out` also writes the viewer with the resolved view and violations embedded.

**Changed since delivery.** [[FR-108-build-depviewer-from-a-clone-like-a-release]] removed the wrapper `./depviewer`, [[FR-049-report-violations-as-sarif]] added `--format sarif`, and [[FR-070-read-dependencies-from-compiled-classes]], [[FR-105-run-the-projects-build-only-when-trusted]] (its option is gone since [[FR-147-use-the-project-s-toolchain-on-every-scan]]) and [[FR-116-exclude-folders-from-a-scan]] added scan options, [[FR-080-mark-the-new-dependencies-of-a-grown-cycle]] added `--before` and [[FR-050-check-only-the-files-a-change-touches]] added `--changed`. `check` also exits 2 when the scan fails ([[FR-007-skip-a-language-whose-toolchain-is-missing]]).

## Acceptance criteria

- [x] `check` on the fixture with `test/fixture-architecture.json` exits 1.
- [x] A project with `architecture.json` in its root is checked without `--rules`, and `check --model build/fixture.json` without `--rules` exits 2.
- [x] `check --model` on a model whose `file` node has the `path` `""` or `5` exits 2.
- [x] `check --model` on a model with a node whose `q` is `5`, or with the `edgeKinds` `[1]` or `["uses", "uses"]`, exits 2.
- [x] A name-based `error` violation from Kotlin code makes `check` exit 1.
- [x] `check --model build/fixture.json` gives the same JSON, except `generated`, as checking the project directory.

## Hierarchy

- **Parent:** [[FR-035-run-the-check-from-the-command-line-and-in-ci]]
- **Children:** none.
