---
id: FR-118
type: functional-requirement
title: "Name a plain source root's module after its project folder"
status: draft
created: 2026-12-10
updated: 2026-12-22
sources: ["[[SRC-058-findings-from-scanning-depviewer-with-itself]]"]
related: ["[[CON-006-persisted-view-keys-keep-their-meaning]]", "[[ISS-023-renaming-a-plain-source-root-s-module-without-a-migration-br]]", "[[ISS-026-entity-domain-terms-lack-their-blocks-and-four-concepts-have]]"]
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
delivery-checked: "2026-12-22T00:52:31Z"
---

# Name a plain source root's module after its project folder

## Rationale

A plain source root is named after the folder the user scanned. The jvm extractor's files became the module `src` in one scan and `depviewer` in the next, only because the scan started from a differently named folder.

This changed [[FR-002-find-modules-by-their-build-markers]].

## Requirement

Plain source roots, also in a tree without `src/<set>/{java,kotlin}` folders, follow their files' package clauses where they can. Roots form in this order:

1. Each file whose folder ends in its package path gives a root: `extractors/jvm/src/depviewer/Main.java` with `package depviewer` gives `extractors/jvm/src`.
2. Each other file joins the nearest root above it.
3. A file with no root above it makes its folder a root, shallowest folders first, so deeper files of step 3 join it.

The default package names no folder, so its files take steps 2 and 3. No root lies above the scanned folder: a package path that starts above it gives the scanned folder. When one scanned folder holds another, their common files take the roots of the wider one.

A root never takes in the files of another root, plain or `src/<set>/{java,kotlin}`.

The module is named after the root's folder, or after the folder above it when the root's folder is called `src`. Plain roots with one name merge into one module, as modules with one name do in every language. When two of their files get one path, the scan keeps the first by sorted path, drops the other before extraction and prints a note naming both.

Jars, `target/classpath.txt` and compiled classes ([[FR-106-read-what-an-existing-build-wrote]], [[FR-070-read-dependencies-from-compiled-classes]]) of a plain root are also looked for in the folder above a root called `src` and in the scanned folder. So that no dependency is invented, a compiled class is not read for a plain root when its source is unclear: in a project with source sets, or when it fits several files equally well, also one left out for another with the same path.

The new names change every persisted key that holds a plain root's module name: `R:<module>`, `P:<module>:<package>` and `F:<module>:<path>`, whose path also becomes relative to the new root. `module:<name>` selectors in architecture files stop matching, so `check` results change, and the fingerprints in a `check --baseline` file ([[FR-039-accept-existing-violations-in-a-baseline]]) change, so baselined violations on such modules count as new. Saved views and rules on such modules need editing by hand, and the release notes say so. No migration is planned, because the old name depended on where the scan started, an exception [[CON-006-persisted-view-keys-keep-their-meaning]] names.

## Acceptance criteria

- [ ] `extractors/jvm/src/depviewer/*.java` gives the module `jvm`, whether the scan starts at the repository root, at `extractors/` or at a copy of the repository named `src`.
- [ ] `tools/codegen/Gen.java` with `package codegen` gives the root `tools` and the module `tools`.
- [ ] `scripts/Run.java` with `package a.b` gives the root `scripts` and the module `scripts`.
- [ ] A default-package `Hello.java` next to `extractors/` gives a module of its own, and the files of `extractors/jvm/src/` stay in `jvm`.
- [ ] `kt/src/A.kt` with `package com.acme` and `kt/src/util/B.kt` with `package com.acme.util` are both in the module `kt`.
- [ ] `services/a/src/X.java` and `libs/a/src/Y.java` are both in the one module `a`. With `services/a/src/Main.java` and `libs/a/src/Main.java`, the model holds the one from `libs/a/src/`, and the scan prints a note naming both files.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
