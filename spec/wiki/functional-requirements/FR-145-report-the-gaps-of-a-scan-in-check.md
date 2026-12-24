---
id: FR-145
type: functional-requirement
title: Report the gaps of a scan in check
status: review
created: 2026-12-22
updated: 2026-12-24
sources: ["[[SRC-067-chat-gaps-in-a-scan]]", "[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]"]
related: ["[[ISS-033-how-should-checks-report-incomplete-go-coverage]]", "[[DT-026-complete]]", "[[CC-006-exactness-before-completeness]]", "[[ISS-065-should-check-fail-by-default-when-the-scan-skipped-code]]", "[[ISS-066-the-model-has-no-format-version-and-no-explicit-keys]]", "[[FR-148-say-how-to-complete-a-scan]]", "[[FR-160-write-the-model-in-one-versioned-format]]", "[[FR-036-provide-the-check-command-and-its-exit-codes]]", "[[FR-039-accept-existing-violations-in-a-baseline]]", "[[FR-047-serve-scan-query-and-check-over-mcp]]", "[[FR-079-run-the-check-in-a-github-action]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-035-run-the-check-from-the-command-line-and-in-ci]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order:
goal: ["[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]"]
delivery: implemented
delivery-checked: "2026-12-24T02:28:24+00:00"
---

# Report the gaps of a scan in check

## Rationale

A check without violations looks the same whether the scan saw everything or skipped a module. A reviewer cannot tell which dependencies are missing ([[ISS-033-how-should-checks-report-incomplete-go-coverage]]).

## Requirement

Every report of `check` lists the gaps of its scan, apart from the violations:

- **Skipped:** each module or language that was not scanned, with the reason ([[FR-007-skip-a-language-whose-toolchain-is-missing]]).
- **Without files:** each module that was scanned but has no file of the language in the model, such as a Go module whose build constraints leave out every file. It never changes the exit code, because a module with only a `tools.go` is normal. The maintainer decided this on 2026-12-24, when they approved the plan.
- **Errors:** each language with errors, with their number ([[FR-119-count-errors-per-language-and-mark-incomplete-languages]]).
- **Known limits:** each kind of dependency the extractor of a scanned language never records, such as Go's side-effect imports ([[FR-112-derive-go-dependencies-from-the-type-checker]]).

The text report lists them before its last line. The JSON report ([[FR-038-report-violations-as-versioned-json]]) has them in a field `gaps`, still with `format: 1`. The SARIF report ([[FR-049-report-violations-as-sarif]]) has them as notifications of the run, not as results, so they annotate no line of code. The model carries what was skipped ([[FR-160-write-the-model-in-one-versioned-format]]), so `check --model` reports the same gaps. For a model without this information, the report says that skipped inputs are unknown.

Code that was not seen fails the check ([[ISS-065-should-check-fail-by-default-when-the-scan-skipped-code]]):

- **Skipped input:** `check` exits 2 when an input was skipped or skipped inputs are unknown, also when there are violations. With `--allow-incomplete` it does not.
- **Errors** fail the check with exit code 2 only with `--require-complete`, because some are expected, such as Java references to Kotlin.
- **Both options** together exit 2 as misuse. Known limits never change the exit code.
- **The report** is written in full first. This holds with `--fail-on never` too, which is about violations only.
- **MCP:** the tool `check` returns the report with its gaps, not an error, so an agent sees what is missing. `update_baseline` takes `allowIncomplete`.
- **The GitHub Action** lists what was skipped and the violations in its log, keeps the path of the report in its output `sarif` and fails the step. It uploads no report of a scan that skipped code, because GitHub would show the alerts of that code as fixed. It takes an input for `--allow-incomplete`, which lets the step pass and still uploads nothing.
- **Two meanings of exit code 2:** on an incomplete scan the report is written, on invalid input there is none. MCP and the Action tell them apart by that.
- **The baseline:** `--update-baseline` on such a scan exits 2 and leaves the file unchanged, because it would drop the entries of the code it did not see. With `--allow-incomplete` it writes.
- **Without a scan:** when `check` has nothing to do, because the checked views have no rules or patterns and neither `--out` nor `--update-baseline` is given, it exits 0 as today and lists no gaps.

> [!note] What MCP, the GitHub Action, `--update-baseline` and both options together do was the agent's proposal. The maintainer approved it with the plan on 2026-12-24.

`scan`, `query` and `init` keep their exit codes. The release notes say that a CI job without the toolchain of a language now fails, and name `--allow-incomplete`. This changed [[FR-036-provide-the-check-command-and-its-exit-codes]], [[FR-039-accept-existing-violations-in-a-baseline]], [[FR-047-serve-scan-query-and-check-over-mcp]] and [[FR-079-run-the-check-in-a-github-action]]. Folders left out with `--exclude` or the `exclude` list of the architecture file ([[FR-116-exclude-folders-from-a-scan]]) are no gap. A module without any file to scan is none either, because it has none, its files are excluded, or it has only tests and the check runs with `--no-tests`.

The viewer does not change.

## Acceptance criteria

- [x] A check of a project with a Go and a Dart module, without a Dart SDK, names the skipped Dart module and the reason in the text, JSON and SARIF reports, and exits 2. With a broken `error` rule it exits 2 too, and the report still lists the violation.
- [x] The same check with `--allow-incomplete` exits 0 when no rule is broken and 1 with a broken `error` rule, and lists the same gaps.
- [x] The MCP tool `check` on that project returns the report with the skipped module.
- [x] `check --update-baseline` on that project exits 2 and leaves the baseline byte-identical. With `--allow-incomplete` it writes the file, and so does the MCP tool with `allowIncomplete`.
- [x] `check --allow-incomplete --require-complete` exits 2 with a message that names both options.
- [x] The GitHub Action on that project names the skipped module, uploads nothing and fails. With the input for `--allow-incomplete` it passes when no rule is broken, and uploads nothing either.
- [x] With an invalid architecture file, the MCP tool `check` still returns an error, and the Action sets no `sarif` output.
- [x] A check of `test/fixture-dart/` without `.dart_tool/` reports Dart with its number of errors and exits 0 when no rule is broken. With `--require-complete` it exits 2.
- [x] A check of a Go project that has `import _ "embed"` names side-effect imports as a known limit, and exits 0 with `--require-complete`.
- [x] `check --model` on a model of the first project gives the same `gaps` as the check of its folder.
- [x] `check --model` on a model written by an earlier version exits 2 and says that skipped inputs are unknown.
- [x] On a scan with a skipped module, `check --fail-on never` exits 2.
- [x] A check with `--exclude` lists no gap for the excluded folder and exits 0 with `--require-complete`.
- [x] Without a Dart SDK, `check --require-complete` lists no gap and exits 0 for a project whose Dart package has no source file, only excluded ones, or only tests with `--no-tests`.
- [x] A check of a Go project with a module whose only file is left out by its build constraints names that module, and exits 0 with `--require-complete`.

## Hierarchy

- **Parent:** [[FR-035-run-the-check-from-the-command-line-and-in-ci]]
- **Children:** none.
