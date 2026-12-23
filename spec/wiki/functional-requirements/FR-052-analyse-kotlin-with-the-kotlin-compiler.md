---
id: FR-052
type: functional-requirement
title: Analyse Kotlin with the Kotlin compiler
status: draft
created: 2026-11-27
updated: 2026-12-23
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-023-github-issue-7-kotlin-exact-resolution-with-the-kotlin-compiler-or-a-language-serv]]", "[[SRC-054-chat-the-open-gaps-of-m5]]", "[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]"]
related: ["[[ISS-006-how-is-the-projects-kotlin-version-read-without-running-gradle]]", "[[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]]", "[[FR-070-read-dependencies-from-compiled-classes]]", "[[FR-099-keep-classes-with-the-same-name-in-different-modules]]", "[[ISS-020-delivered-requirements-still-state-what-later-requirements-c]]", "[[ISS-024-small-contradictions-between-pages]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-051-analyse-more-languages]]"]
building-blocks: ["[[BB-011-jvm-extractor]]"]
priority: Should
lane: backbone
order: 1
goal: []
delivery:
delivery-checked:
---

# Analyse Kotlin with the Kotlin compiler

## Rationale

Requested in [[SRC-023-github-issue-7-kotlin-exact-resolution-with-the-kotlin-compiler-or-a-language-serv|issue #7]].

## Requirement

Kotlin with the Kotlin compiler is analysed by an extractor inside the `jvm` extractor, for the project's Kotlin version, so Kotlin becomes exact, following the checklist "Adding a language" in `extractors/AGENTS.md`. The project's version is read from the Kotlin plugin in the `plugins` block or from `gradle/libs.versions.toml`, never by running Gradle. Reading it runs no code of the project, so it needs no `--trust-project`. The compiler that runs is always one depviewer pins, never one the project brings, because depviewer supports only the versions it was tested with ([[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]], [[CON-014-a-scan-runs-no-code-of-the-scanned-project]], [[CON-003-no-network-access-during-a-scan]]). Which pinned compiler serves a declared version is part of this requirement's own spec. If neither declares it, the next step of [[FR-010-choose-the-toolchain-in-a-fixed-order]] applies ([[ISS-006-how-is-the-projects-kotlin-version-read-without-running-gradle]]).

## Acceptance criteria

- [ ] `test/checks/jvm.py` passes with Kotlin recorded as `exact: true`.
- [ ] A call to an overloaded Kotlin function links to the overload the compiler selects.
- [ ] A Kotlin class with the same qualified name as a Java or Kotlin class in another module stays a node of its own, as [[FR-099-keep-classes-with-the-same-name-in-different-modules]] keeps Java classes apart.

## Hierarchy

- **Parent:** [[FR-051-analyse-more-languages]]
- **Children:** none.

> [!note] Open points
> Needs its own spec.
