---
id: FR-145
type: functional-requirement
title: Report the gaps of a scan in check
status: draft
created: 2026-12-22
updated: 2026-12-23
sources: ["[[SRC-067-chat-gaps-in-a-scan]]"]
related: ["[[ISS-033-how-should-checks-report-incomplete-go-coverage]]", "[[DT-026-complete]]", "[[CC-006-exactness-before-completeness]]", "[[ISS-065-should-check-fail-by-default-when-the-scan-skipped-code]]", "[[ISS-066-the-model-has-no-format-version-and-no-explicit-keys]]", "[[FR-148-say-how-to-complete-a-scan]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-035-run-the-check-from-the-command-line-and-in-ci]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order:
goal: ["[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]"]
delivery:
delivery-checked:
---

# Report the gaps of a scan in check

## Rationale

A check without violations looks the same whether the scan saw everything or skipped a module. A reviewer cannot tell which dependencies are missing ([[ISS-033-how-should-checks-report-incomplete-go-coverage]]).

## Requirement

Every report of `check` lists the gaps of its scan, apart from the violations:

- **Skipped:** each module or language that was not scanned, with the reason ([[FR-007-skip-a-language-whose-toolchain-is-missing]]).
- **Errors:** each language with errors, with their number ([[FR-119-count-errors-per-language-and-mark-incomplete-languages]]).
- **Known limits:** each kind of dependency the extractor of a scanned language never records, such as Go's side-effect imports ([[FR-112-derive-go-dependencies-from-the-type-checker]]).

The text report lists them before its last line. The JSON report ([[FR-038-report-violations-as-versioned-json]]) has them in a field `gaps`, still with `format: 1`. The SARIF report ([[FR-049-report-violations-as-sarif]]) has them as notifications of the run, not as results, so they annotate no line of code. The model carries what was skipped, so `check --model` reports the same gaps. For a model without this information, the report says that skipped inputs are unknown.

Gaps do not change the exit code. With `--require-complete`, `check` exits 2 when an input was skipped, a language has errors or skipped inputs are unknown, also when there are violations. The report is written in full first. This holds with `--fail-on never` too, which is about violations only. Known limits never change the exit code. Folders left out with `--exclude` or the `exclude` list of the architecture file ([[FR-116-exclude-folders-from-a-scan]]) are no gap.

The viewer does not change.

## Acceptance criteria

- [ ] A check of a project with a Go and a Dart module, without a Dart SDK, names the skipped Dart module and the reason in the text, JSON and SARIF reports, and exits 0 when no rule is broken.
- [ ] The same check with `--require-complete` exits 2. With a broken `error` rule it exits 2 too, and the report still lists the violation.
- [ ] A check of `test/fixture-dart/` without `.dart_tool/` reports Dart with its number of errors.
- [ ] A check of a Go project that has `import _ "embed"` names side-effect imports as a known limit, and exits 0 with `--require-complete`.
- [ ] `check --model` on a model of the first project gives the same `gaps` as the check of its folder.
- [ ] `check --require-complete --model` on a model written by an earlier version exits 2 and says that skipped inputs are unknown.
- [ ] On an incomplete scan, `check --require-complete --fail-on never` exits 2.
- [ ] A check with `--exclude` lists no gap for the excluded folder and exits 0 with `--require-complete`.

## Hierarchy

- **Parent:** [[FR-035-run-the-check-from-the-command-line-and-in-ci]]
- **Children:** none.
