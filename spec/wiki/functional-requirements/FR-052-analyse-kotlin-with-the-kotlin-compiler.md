---
id: FR-052
type: functional-requirement
title: Analyse Kotlin with the Kotlin compiler
status: draft
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-023-github-issue-7-kotlin-exact-resolution-with-the-kotlin-compiler-or-a-language-serv]]", "[[SRC-054-chat-the-open-gaps-of-m5]]", "[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]", "[[SRC-072-chat-use-only-the-project-s-toolchain-also-for-kotlin]]"]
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

Requested in [[SRC-023-github-issue-7-kotlin-exact-resolution-with-the-kotlin-compiler-or-a-language-serv|issue #7]]. [[DR-004-kotlin-is-analysed-by-the-project-s-kotlin-compiler]] gives the reasons for the compiler and against analysis by name.

## Requirement

Kotlin with the Kotlin compiler is analysed by an extractor inside the `jvm` extractor, for the project's Kotlin version, so Kotlin becomes exact, following the checklist "Adding a language" in `extractors/AGENTS.md`. The project's version is read from the Kotlin plugin in the `plugins` block, from `gradle/libs.versions.toml` or, for Maven, from the Kotlin plugin in `pom.xml`, never by running Gradle or Maven. The compiler that runs is the project's own, and depviewer downloads none ([[DR-004-kotlin-is-analysed-by-the-project-s-kotlin-compiler]]).

The compiler is chosen in the order of [[FR-010-choose-the-toolchain-in-a-fixed-order]], without a pinned download: the override, the project's version in the local caches of Gradle and Maven, where a build puts it, then `kotlinc` on the `PATH`. If the project declares no version that depviewer can read, `kotlinc` on the `PATH` is next ([[ISS-006-how-is-the-projects-kotlin-version-read-without-running-gradle]]). Like any toolchain, it is used only in the range of versions the extractor supports.

Without a supported compiler, the Kotlin code is skipped with the cause `toolchain-missing` ([[FR-148-say-how-to-complete-a-scan]]), which suggests to build the project once and scan again. Java is still scanned.

The compiler replaces the built-in Kotlin parser and the resolution by name ([[FR-004-analyse-kotlin-by-name]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]]), which are removed and do not stay as a fallback.

`javac` gets the types of the project's Kotlin declarations from this analysis, also when the project's current code is not compiled. Java references to Kotlin then resolve as those to Java do, instead of by name ([[FR-062-link-java-references-to-kotlin-declarations]], [[ISS-087-java-loses-common-references-to-kotlin-declarations]]).

## Acceptance criteria

- [ ] `test/checks/jvm.py` passes with Kotlin recorded as `exact: true`.
- [ ] A call to an overloaded Kotlin function links to the overload the compiler selects.
- [ ] A Kotlin class with the same qualified name as a Java or Kotlin class in another module stays a node of its own, as [[FR-099-keep-classes-with-the-same-name-in-different-modules]] keeps Java classes apart.
- [ ] Without compiled classes of the project, each Java form in the table of [[ISS-087-java-loses-common-references-to-kotlin-declarations]] links to the Kotlin declaration it uses.
- [ ] A Kotlin call of a member that a Java class inherits from a Kotlin class links to that member.
- [ ] A Java reference that links to a Kotlin member or constructor by name today still links to it, not only to its class.
- [ ] After a build with Gradle and after one with Maven, a scan without network finds the project's Kotlin compiler and records its version and `source: project`.
- [ ] Without a supported Kotlin compiler, a scan downloads nothing, skips the Kotlin code with `toolchain-missing` and still scans Java.
- [ ] The built-in Kotlin parser and the resolution by name are gone from the code.
- [ ] Valid Java code that calls, extends, implements and throws the project's Kotlin types gives no Java errors when all libraries are on the classpath.

## Hierarchy

- **Parent:** [[FR-051-analyse-more-languages]]
- **Children:** none.

> [!note] Open points
> Needs its own spec. A short trial comes first and answers:
>
> 1. Can depviewer find the project's compiler reliably in the caches of Gradle and Maven?
> 2. How wide a range of Kotlin versions can one extractor support? The compiler's internal interfaces change between versions.
> 3. Can that compiler give `javac` usable types without a build of the current code and with libraries missing? If not, the alternative is to give `javac` the compiled classes of an existing build, which [[FR-163-make-classes-enough-for-java-next-to-kotlin]] does with `--classes`.
> 4. How much slower is a scan?
> 5. How do Java references to Kotlin appear when the Kotlin code is skipped?
>
> The examples of the open Issues about analysis by name become test cases here. Until then the built-in parser gets no new language rules. Each of those Issues is still decided on its own, also those about crashes.
>
> The delivery of this requirement updates the pages that describe today's behaviour:
>
> - [[FR-007-skip-a-language-whose-toolchain-is-missing]], [[FR-010-choose-the-toolchain-in-a-fixed-order]] and [[CC-002-extractor-contract]]: Kotlin stops the scan without its toolchain.
> - [[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]: a Kotlin project needs only a JDK.
> - [[FR-148-say-how-to-complete-a-scan]]: the advice for `toolchain-missing`, and the cause `java-kotlin-references`.
> - [[FR-108-build-depviewer-from-a-clone-like-a-release]], [[DN-001-developer-machine]], [[BB-011-jvm-extractor]] and [[CON-010-extractors-pin-their-dependencies]], with the root `AGENTS.md` and `docs/quick-start.md`: a build needs only Go and a JDK. If the extractor is built against the Kotlin compiler, it needs that too ([[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]).
