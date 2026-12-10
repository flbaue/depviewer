---
id: FR-118
type: functional-requirement
title: "Name a plain source root's module after its project folder"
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

# Name a plain source root's module after its project folder

## Rationale

A plain source root is named after the folder the user scanned ([[FR-002-find-modules-by-their-build-markers]]). The jvm extractor's files became the module `src` in one scan and `depviewer` in the next, only because the scan started from a differently named folder.

## Requirement

A plain source root is the folder its files' package clauses point to: `extractors/jvm/src/depviewer/Main.java` with `package depviewer` gives the root `extractors/jvm/src`. Where a file's folder does not end in its package path, that folder is the root. The module is named after the root's folder, or after the folder above it when the root's folder is called `src`, as Maven and Gradle modules are named after the folder above `src/main/java`. Two modules with one name stay apart ([[FR-099-keep-classes-with-the-same-name-in-different-modules]]).

The new names change the view key `R:<module>` of plain roots. Saved views keyed on the old name lose their group, and the release notes say so. No migration is planned, because the old name depended on where the scan started.

## Acceptance criteria

- [ ] `extractors/jvm/src/depviewer/*.java` gives the module `jvm`, whether the scan starts at the repository root, at `extractors/` or at a copy of the repository named `src`.
- [ ] `tools/codegen/Gen.java` with `package codegen` gives the root `tools` and the module `tools`.
- [ ] `scripts/Run.java` with `package a.b` gives the root `scripts` and the module `scripts`.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
