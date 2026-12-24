---
id: FR-011
type: functional-requirement
title: Record the provenance of every language and module
status: review
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-028-github-issue-12-toolchain-selection-user-s-first-pinned-fallback-and-analysis-prov]]", "[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]"]
related: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[ISS-007-should-the-provenance-record-the-extractors-own-version]]", "[[ISS-009-results-can-differ-between-machines]]", "[[CC-006-exactness-before-completeness]]", "[[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]", "[[FR-147-use-the-project-s-toolchain-on-every-scan]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Must
lane: backbone
order: 10
goal: []
delivery: implemented
delivery-checked: "2026-12-24T20:45:00+00:00"
---

# Record the provenance of every language and module

## Rationale

Architecture checks and the viewer must be able to tell the user how far a result can be trusted.

## Requirement

The model carries an `analysis` list with one entry per language and set of modules: tool, version, source (`override`, `project`, `path`, `pinned`), `exact`, the extractor's name and version ([[ISS-007-should-the-provenance-record-the-extractors-own-version]]) and `errors` when its toolchain reported any ([[FR-119-count-errors-per-language-and-mark-incomplete-languages]]). The viewer's header lists each language and marks name-based ones as approximate and those with errors as incomplete, and a module row's details show tool, version, source and extractor. Violations report `exact` from it ([[FR-038-report-violations-as-versioned-json]]).

## Acceptance criteria

- [x] A scan of `test/fixture/` records `java` and `kotlin` with `exact: true`. A model from before [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] has `exact: false` for `kotlin`, and the viewer and the reports still say so.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
