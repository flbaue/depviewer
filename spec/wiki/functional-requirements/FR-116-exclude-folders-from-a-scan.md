---
id: FR-116
type: functional-requirement
title: "Exclude folders from a scan"
status: draft
created: 2026-12-10
updated: 2026-12-10
sources: ["[[SRC-058-findings-from-scanning-depviewer-with-itself]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
release: m6-easy-start
lane: backbone
order:
goal: []
delivery:
delivery-checked:
---

# Exclude folders from a scan

## Rationale

A scan of depviewer's own repository root with `--no-tests` found 21 modules: 17 below `test/` and only 4 of depviewer's own. `--no-tests` skips test source folders, not whole projects that serve as fixtures, and the only workaround was to scan a copy with `test/` deleted. Inside a Go module, discovery also walks `build/`, where depviewer's checks leave Go projects.

## Requirement

The scan, `check` and `query` take a repeatable `--exclude <glob>`, and their MCP tools ([[FR-047-serve-scan-query-and-check-over-mcp]]) take an `exclude` list. The [[DT-014-architecture-file|architecture file]] takes a top-level `"exclude"` list of the same globs. Every command that scans reads it: the scan from the file given with `--views`, `check` and every `query` from the file given with `--rules`, and all of them else from `architecture.json` in the first scanned folder. All lists apply together. With `--model` nothing is scanned, so no list applies. The scan reads only `exclude` from the file: when the file cannot be read, it prints a warning and goes on, so its exit code does not change.

A glob matches `/`-separated paths: `*` within one folder or file name, `**` across folders. Globs from the command line are relative to each scanned folder, globs from the architecture file to that file's folder. A matched file is left out, and a matched folder is skipped whole, with its build markers ([[FR-002-find-modules-by-their-build-markers]]). The folders discovery already skips stay skipped.

## Acceptance criteria

- [ ] `depviewer --no-tests --exclude 'test/**' --exclude build .` on depviewer's repository gives only its own five modules: `depviewer-typescript-extractor`, `depviewer_dart_extractor`, `github.com/flbaue/depviewer`, `depviewer-go-extractor` and `jvm` ([[FR-117-scan-java-and-kotlin-files-outside-every-source-root]]).
- [ ] With `test/fixture-ts-mono/architecture.json` holding `"exclude": ["packages/app"]`, the scan of `test/fixture-ts-mono/`, `check`, `query cycles` and `query dependents module:@acme/core` leave `@acme/app` out. Adding `--exclude packages/core` leaves `@acme/core` out as well.
- [ ] `--exclude 'packages/core/src/price.ts'` leaves `price.ts` out of the model of `test/fixture-ts-mono/`, and `packages/core/src/index.ts` stays.
- [ ] A scan next to an `architecture.json` that is not valid JSON prints a warning and exits 0, as it does today.
- [ ] The MCP tools for the scan and `query` with `exclude: ["packages/app"]` give the same model and answers as the CLI with `--exclude packages/app`.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
