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

A plain source root is named after the folder the user scanned. The jvm extractor's files became the module `src` in one scan and `depviewer` in the next, only because the scan started from a differently named folder.

This changes [[FR-002-find-modules-by-their-build-markers]] ("else the folder"). The implement run of this requirement rewrites FR-002.

## Requirement

Every plain source root, also the one of a tree without `src/<set>/{java,kotlin}` folders, is the folder its files' package clauses point to. `extractors/jvm/src/depviewer/Main.java` with `package depviewer` gives the root `extractors/jvm/src`. Where a file's folder does not end in its package path, that folder is the root. When roots nest, the outermost one holds the files of all of them.

The module is named after the root's folder, or after the folder above it when the root's folder is called `src`. Plain roots with one name merge into one module, as modules with one name do in every language.

The new names change every persisted key that holds a plain root's module name: `R:<module>`, `P:<module>:<package>` and `F:<module>:<path>`, whose path also becomes relative to the new root. `module:<name>` selectors in architecture files stop matching, so `check` results change. Saved views and rules on such modules need editing by hand, and the release notes say so. No migration is planned, because the old name depended on where the scan started.

## Acceptance criteria

- [ ] `extractors/jvm/src/depviewer/*.java` gives the module `jvm`, whether the scan starts at the repository root, at `extractors/` or at a copy of the repository named `src`.
- [ ] `tools/codegen/Gen.java` with `package codegen` gives the root `tools` and the module `tools`.
- [ ] `scripts/Run.java` with `package a.b` gives the root `scripts` and the module `scripts`.
- [ ] `kt/src/A.kt` with `package com.acme` and `kt/src/util/B.kt` with `package com.acme.util` are both in the module `kt`.
- [ ] `services/a/src/X.java` and `libs/a/src/Y.java` are both in the one module `a`.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
