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

A scan of depviewer's own repository root found 21 modules, 16 of them test fixtures below `test/`. `--no-tests` skips test source folders, not whole projects that serve as fixtures, and the only workaround was to scan a copy with `test/` deleted.

## Requirement

The scan, `check`, `query` and the MCP tools ([[FR-047-serve-scan-query-and-check-over-mcp]]) take a repeatable `--exclude <glob>`, and the [[DT-014-architecture-file|architecture file]] takes a top-level `"exclude"` list of the same globs. Both lists apply together.

A glob matches `/`-separated paths relative to each scanned folder: `*` within one folder or file name, `**` across folders. A matched file is left out, and a matched folder is skipped whole, with its build markers ([[FR-002-find-modules-by-their-build-markers]]). The folders [[FR-002-find-modules-by-their-build-markers]] already skips stay skipped.

## Acceptance criteria

- [ ] `depviewer --no-tests --exclude 'test/**' .` on depviewer's repository gives only its own modules: `depviewer-typescript-extractor`, `depviewer_dart_extractor`, `github.com/flbaue/depviewer`, `depviewer-go-extractor` and the jvm extractor's module ([[FR-117-scan-java-and-kotlin-files-outside-every-source-root]]).
- [ ] An architecture file with `"exclude": ["packages/app"]` next to `test/fixture-ts-mono/` leaves `@acme/app` out of the scan, `check` and `query`, and `--exclude packages/core` on the command line leaves `@acme/core` out as well.
- [ ] `--exclude '**/*.g.dart'` leaves the generated Dart files of a fixture out of the model.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
