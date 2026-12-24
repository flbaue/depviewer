---
id: FR-052
type: functional-requirement
title: Analyse Kotlin with the Kotlin compiler
status: draft
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-023-github-issue-7-kotlin-exact-resolution-with-the-kotlin-compiler-or-a-language-serv]]", "[[SRC-054-chat-the-open-gaps-of-m5]]", "[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]"]
related: ["[[ISS-006-how-is-the-projects-kotlin-version-read-without-running-gradle]]", "[[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]]", "[[FR-070-read-dependencies-from-compiled-classes]]", "[[FR-099-keep-classes-with-the-same-name-in-different-modules]]", "[[ISS-020-delivered-requirements-still-state-what-later-requirements-c]]", "[[ISS-024-small-contradictions-between-pages]]", "[[ISS-087-java-loses-common-references-to-kotlin-declarations]]"]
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

Requested in [[SRC-023-github-issue-7-kotlin-exact-resolution-with-the-kotlin-compiler-or-a-language-serv|issue #7]]. Analysis by name needs ever more rules of the Kotlin language, until depviewer maintains a Kotlin parser of its own. The maintainer does not want that (decided on 2026-12-24).

## Requirement

Kotlin with the Kotlin compiler is analysed by an extractor inside the `jvm` extractor, for the project's Kotlin version, so Kotlin becomes exact, following the checklist "Adding a language" in `extractors/AGENTS.md`. The project's version is read from the Kotlin plugin in the `plugins` block or from `gradle/libs.versions.toml`, never by running Gradle. The compiler that runs is always one depviewer pins, never one the project brings, because depviewer supports only the versions it was tested with ([[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]], [[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]], [[CON-003-no-network-access-during-a-scan]]). Which pinned compiler serves a declared version is part of this requirement's own spec. If neither declares it, the next step of [[FR-010-choose-the-toolchain-in-a-fixed-order]] applies ([[ISS-006-how-is-the-projects-kotlin-version-read-without-running-gradle]]).

The compiler replaces the built-in Kotlin parser and the resolution by name ([[FR-004-analyse-kotlin-by-name]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]]), which are removed and do not stay as a fallback.

`javac` gets the types of the project's Kotlin declarations from this analysis, without a build of the project. Java references to Kotlin then resolve as those to Java do, instead of by name ([[FR-062-link-java-references-to-kotlin-declarations]], [[ISS-087-java-loses-common-references-to-kotlin-declarations]]).

## Acceptance criteria

- [ ] `test/checks/jvm.py` passes with Kotlin recorded as `exact: true`.
- [ ] A call to an overloaded Kotlin function links to the overload the compiler selects.
- [ ] A Kotlin class with the same qualified name as a Java or Kotlin class in another module stays a node of its own, as [[FR-099-keep-classes-with-the-same-name-in-different-modules]] keeps Java classes apart.
- [ ] In a project that was never built, each Java form in the table of [[ISS-087-java-loses-common-references-to-kotlin-declarations]] links to the Kotlin declaration it uses.
- [ ] A Kotlin call of a member that a Java class inherits from a Kotlin class links to that member.
- [ ] A Java reference that links to a Kotlin member or constructor by name today still links to it, not only to its class.
- [ ] The built-in Kotlin parser and the resolution by name are gone from the code.
- [ ] Valid Java code that calls, extends, implements and throws the project's Kotlin types gives no Java errors when all libraries are on the classpath.

## Hierarchy

- **Parent:** [[FR-051-analyse-more-languages]]
- **Children:** none.

> [!note] Open points
> Needs its own spec. A short trial comes first and answers:
>
> 1. Can the pinned compiler give `javac` usable types without a build and with libraries missing? If not, the alternative is to give `javac` the compiled classes of an existing build, which needs a requirement of its own.
> 2. How large is the compiler's download, and how much slower is a scan?
> 3. What does a scan do when the compiler cannot run, for example without network on the first scan? Until now Kotlin needed no download.
>
> The examples of the open Issues about analysis by name become test cases here. Until then the built-in parser gets no new language rules. Each of those Issues is still decided on its own, also those about crashes.
