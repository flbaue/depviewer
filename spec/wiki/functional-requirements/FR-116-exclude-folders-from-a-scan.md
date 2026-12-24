---
id: FR-116
type: functional-requirement
title: "Exclude folders from a scan"
status: draft
created: 2026-12-10
updated: 2026-12-24
sources: ["[[SRC-058-findings-from-scanning-depviewer-with-itself]]"]
related: ["[[ISS-028-selectors-cannot-name-npm-scoped-modules]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order:
goal: []
delivery: implemented
delivery-checked: "2026-12-24T20:47:39+00:00"
---

# Exclude folders from a scan

## Rationale

A scan of depviewer's own repository root with `--no-tests` found 21 modules: 17 below `test/` and only 4 of depviewer's own. `--no-tests` skips test source folders, not whole projects that serve as fixtures, and the only workaround was to scan a copy with `test/` deleted. Inside a Go module, discovery also walks `build/`, where depviewer's checks leave Go projects.

## Requirement

The scan, `check` and `query` take a repeatable `--exclude <glob>`, and their MCP tools ([[FR-047-serve-scan-query-and-check-over-mcp]]) take an `exclude` list. The [[DT-014-architecture-file|architecture file]] takes a top-level `"exclude"` list of the same globs. Every command that scans reads it: the scan from the file given with `--views`, `check` and every `query` from the file given with `--rules`, and all of them else from `architecture.json` in the first scanned folder. Every `query` command accepts `--rules`. All lists apply together.

`check`, `query allowed` and a scan with `--views` read their file as today and fail as today when it is missing or cannot be read. The scan without `--views` and the other `query` commands read only `exclude`. A file given to them with `--rules` that cannot be read exits 2. The `architecture.json` they find on their own is optional: without it they print nothing, and when it cannot be read they print a warning and go on with their usual exit code. With `--model` nothing is scanned, and `--exclude` together with `--model` exits 2, as the other scan options do.

A glob matches `/`-separated paths: `*` within one folder or file name, `**` across folders. Globs from the command line are relative to each scanned folder, globs from the architecture file to that file's folder. A matched file is left out, and a matched folder is skipped whole, with its build markers ([[FR-002-find-modules-by-their-build-markers]]). The folders discovery already skips stay skipped.

## Acceptance criteria

- [ ] `depviewer --no-tests --exclude 'test/**' --exclude build .` on depviewer's repository gives only its own modules: `depviewer-typescript-extractor`, `depviewer_dart_extractor`, `github.com/flbaue/depviewer`, `depviewer-go-extractor`, `jvm` and the four source roots of its plugin for Kotlin ([[FR-117-scan-java-and-kotlin-files-outside-every-source-root]]).
- [ ] With `test/fixture-ts-mono/architecture.json` holding `"exclude": ["packages/app"]`, the scan of `test/fixture-ts-mono/`, `check`, `query cycles` and `query dependents 'module:*acme/core'` leave `@acme/app` out. Without that file, `--exclude packages/core` leaves `@acme/core` out of the scan, and `query dependents 'module:*acme/core'` then exits 2 with "selects nothing". Until the `@` criterion of [[FR-027-select-code-by-patterns]] is built, a selector cannot name `@acme/core` exactly ([[ISS-028-selectors-cannot-name-npm-scoped-modules]]).
- [ ] `--exclude 'packages/core/src/price.ts'` leaves `price.ts` out of the model of `test/fixture-ts-mono/`, and `packages/core/src/index.ts` stays.
- [ ] A scan without `--views` and `query cycles`, next to an `architecture.json` that is not valid JSON, each print a warning and exit as they do without the file. `check` there exits 2.
- [ ] Without an `architecture.json`, the scan prints no warning.
- [ ] `query cycles --model deps.json --exclude test` exits 2.
- [ ] The MCP tools for the scan and `query` with `exclude: ["packages/app"]` give the same model and answers as the CLI with `--exclude packages/app`.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
