---
id: FR-070
type: functional-requirement
title: "Read dependencies from compiled classes"
status: review
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-021-github-issue-5-idea-exact-mode-from-compiled-classes-classes-for-java-and-kotlin]]", "[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[FR-106-read-what-an-existing-build-wrote]]", "[[FR-163-read-compiled-classes-over-mcp]]", "[[ISS-195-classmode-innermost-tie-breaking-drops-references]]", "[[ISS-216-five-delivered-requirements-marked-outdated-by-related-only]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-011-jvm-extractor]]", "[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 14
goal: []
delivery: implemented
delivery-checked: "2027-01-02T15:06:59+00:00"
---

# Read dependencies from compiled classes

## Rationale

Class files of a built project hold every call, field access, `new` and type use, resolved by the real compiler and with line numbers, for Java and Kotlin alike. Reading them needs no extra tooling.

## Requirement

The option `--classes` of the scan, `check` and `query` reads compiled output (`target/classes`, `target/test-classes`, `build/classes/{kotlin,java}/{main,test}` of each module) and links the dependencies it finds to the source-based model's files, packages and line spans. Compiler-generated classes (Kotlin companions, lambdas, `WhenMappings`, file facades) are mapped back to their source declarations. A call of an overloaded function links to the overload the compiler chose, and a use between two declarations of the project that the sources miss is added, unless both are in one top-level declaration, where the compiler generates many. Nothing else is removed, and uses of libraries stay as the sources give them, so what bytecode loses (inlined constants, annotations) stays in the model. A class older than its source file and code inlined from another file are left out. Reading the classes runs no build ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]).

## Acceptance criteria

- [x] On `test/fixture/` after a build, a Kotlin call of an overloaded function links to the right overload, and `--classes` changes no dependency, because [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] already resolves the sources.
- [x] A call on the result of a library that the scan does not see is added from the classes.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.

> [!note] Open points
> It stays a requirement of its own, not an option of [[FR-052-analyse-kotlin-with-the-kotlin-compiler]], because it covers Java too and needs a build (decided by the [[STK-004-maintainer]] on 2026-11-27); language servers were rejected as too slow for bulk use. What bytecode loses is kept from the sources, as the requirement says. The test builds the fixture with a pinned Kotlin compiler ([[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]], approved on 2026-12-09).
