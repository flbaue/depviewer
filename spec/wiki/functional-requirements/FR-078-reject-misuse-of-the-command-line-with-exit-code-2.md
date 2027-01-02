---
id: FR-078
type: functional-requirement
title: Reject misuse of the command line with exit code 2
status: review
created: 2026-12-06
updated: 2027-01-01
sources: ["[[SRC-048-chat-the-cli-help-and-misuse-for-agents]]", "[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-009-write-the-viewer-or-the-model]]", "[[FR-036-provide-the-check-command-and-its-exit-codes]]", "[[FR-077-explain-each-command-in-its-help]]", "[[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order: 4
goal: []
delivery: implemented
delivery-checked: "2027-01-01T20:45:05+00:00"
---

# Reject misuse of the command line with exit code 2

## Rationale

Scripts and agents decide by exit code ([[STK-003-ai-coding-agents]]). `check` and `query` exit 2 when they are called wrongly, the scan exits 1 for a wrong call and a failed scan alike, so the caller cannot tell whether to fix the command or the project.

## Requirement

The scan exits 0 when it wrote its file, 1 when the scan failed (a failed jvm extractor or no JDK for Java and Kotlin, as [[CC-002-extractor-contract]] says, no source files, an output file that cannot be written) and 2 on invalid arguments or an invalid architecture file ([[FR-157-show-the-architecture-on-every-scan]]). Invalid arguments are: an unknown option, an option without its value, an output name whose extension is not `.html`, `.htm` or `.json` in any case, a `--rules` or `--template` file that does not exist, the former option `--views`, a later folder that does not exist, and a first argument after the options that is not `check`, `query`, `describe` ([[FR-082-describe-the-architecture-in-a-few-lines]]), `init` ([[FR-085-propose-a-draft-architecture-file]]), `changes` ([[FR-158-review-changes-to-the-architecture-one-by-one]]), `edit` ([[FR-150-open-a-project-in-edit-mode]]), `mcp` ([[FR-047-serve-scan-query-and-check-over-mcp]]) or an existing folder. The last exits 2 with `unknown command "<argument>" (check, query, describe, init, changes, edit, mcp, or a folder to scan)`. `.json` in any case writes the model, `.html` and `.htm` the viewer ([[FR-009-write-the-viewer-or-the-model]]). `check --out` takes `.html` and `.htm` in any case and exits 2 for any other name ([[FR-036-provide-the-check-command-and-its-exit-codes]]). An `-o` file that cannot be written exits 1 with `cannot write <file>: <reason>`. `check --out` keeps its exit 2 for that. The progress lines of `check` and `query` name no temporary file. Without arguments, the scan still reads the current folder.

## Acceptance criteria

- [ ] `depviewer --bogus test/fixture` and `depviewer -o` exit 2 and write nothing. `depviewer -o out.html --no-tests test/fixture` exits 0.
- [ ] `depviewer helpp` exits 2 with `unknown command "helpp" (check, query, describe, init, changes, edit, mcp, or a folder to scan)`.
- [ ] `-o x.txt` exits 2 and writes nothing. `-o deps.JSON` writes the model, `-o deps.htm` the viewer.
- [ ] `check --out report.json` exits 2 and writes nothing.
- [ ] `depviewer test/fixture /nonexistent`, `--rules /nonexistent.json` and `--template /nonexistent.html` exit 2 and write nothing.
- [ ] A scan of a folder without sources exits 1.
- [ ] `-o /nonexistent/x.html` exits 1 with `cannot write /nonexistent/x.html:` and the reason.
- [ ] The output of `query dependents package:com.example.domain test/fixture` names no file in the temporary folder.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
