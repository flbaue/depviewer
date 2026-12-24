---
id: FR-070
type: functional-requirement
title: "Read dependencies from compiled classes"
status: review
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-021-github-issue-5-idea-exact-mode-from-compiled-classes-classes-for-java-and-kotlin]]", "[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[FR-106-read-what-an-existing-build-wrote]]", "[[FR-163-make-classes-enough-for-java-next-to-kotlin]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-011-jvm-extractor]]", "[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 14
goal: []
delivery: outdated
delivery-checked: "2026-12-09T08:48:26Z"
---

# Read dependencies from compiled classes

## Rationale

Class files of a built project hold every call, field access, `new` and type use, resolved by the real compiler and with line numbers, for Java and Kotlin alike. Reading them needs no extra tooling.

## Requirement

The option `--classes` of the scan, `check` and `query` reads compiled output (`target/classes`, `target/test-classes`, `build/classes/{kotlin,java}/{main,test}` of each module) and links the dependencies it finds to the source-based model's files, packages and line spans. Compiler-generated classes (Kotlin companions, lambdas, `WhenMappings`, file facades) are mapped back to their source declarations. A call the scan of the sources links to the wrong overload is linked to the overload the compiler chose, and a use between two declarations of the project that the sources miss is added, unless both are in one top-level declaration, where the compiler generates many. Nothing else is removed, and uses of libraries stay as the sources give them, so what bytecode loses (inlined constants, annotations) stays in the model. A class older than its source file and code inlined from another file are left out. Reading the classes runs no build ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]).

## Acceptance criteria

- [x] On `test/fixture/` after a build, the Kotlin overload that [[FR-061-resolve-kotlin-names-in-a-fixed-order]] links to the first match is linked to the right overload.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.

> [!note] Open points
> It stays a requirement of its own, not an option of [[FR-052-analyse-kotlin-with-the-kotlin-compiler]], because it covers Java too and needs a build (decided by the [[STK-004-maintainer]] on 2026-11-27); language servers were rejected as too slow for bulk use. What bytecode loses is kept from the sources, as the requirement says. The test builds the fixture with a pinned Kotlin compiler ([[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]], approved on 2026-12-09).
