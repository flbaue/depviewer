---
id: FR-052
type: functional-requirement
title: Analyse Kotlin with the Kotlin compiler
status: accepted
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

The compiler is chosen in the order of [[FR-010-choose-the-toolchain-in-a-fixed-order]], without a pinned download: the override, the project's version in the local caches of Gradle and Maven, where a build puts it, then `kotlinc` on the `PATH`. If the project declares no version that depviewer can read, `kotlinc` on the `PATH` is next ([[ISS-006-how-is-the-projects-kotlin-version-read-without-running-gradle]]). Like any toolchain, it is used only in the range of versions the extractor supports. That range starts with Kotlin 2.2 to 2.4 (decided by the maintainer on 2026-12-24).

Without a supported compiler, the Kotlin code is skipped with the cause `toolchain-missing` ([[FR-148-say-how-to-complete-a-scan]]), which suggests to build the project once and scan again. For a version outside the range it names the range. Java is still scanned. Its errors that come from the skipped Kotlin code count towards the same cause and not towards `other-errors`, whose advice would be wrong here.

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
- [ ] `test/checks/jvm.py` passes with the oldest and the newest Kotlin version that each build of the extractor supports. That is more than [[QR-017-every-supported-toolchain-version-is-tested]] asks for, because each build can fail on its own.
- [ ] A project on Kotlin 2.1 has its Kotlin code skipped with `toolchain-missing`, which names the supported range. Java code that uses the skipped code gives no `other-errors`.
- [ ] A Kotlin file with an unresolved name still has its declarations and its other references in the model, and Java code that uses the file's other declarations gives no errors.
- [ ] A scan of the sources of OkHttp 4.12.0 (123 Kotlin files) with Kotlin 2.4.0 on the `PATH` takes at most 30 seconds on a machine with four cores that does nothing else.
- [ ] The built-in Kotlin parser and the resolution by name are gone from the code.
- [ ] Valid Java code that calls, extends, implements and throws the project's Kotlin types gives no Java errors when all libraries are on the classpath.

## Hierarchy

- **Parent:** [[FR-051-analyse-more-languages]]
- **Children:** none.

## Trial

Run on 2026-12-24 with throwaway code outside the repository, on Linux with JDK 21 and four cores. A small plugin for the Kotlin compiler wrote out the resolved references and Java stubs of the declarations.

| Question | Result |
|---|---|
| Can depviewer find the project's compiler? | Yes. One build with Gradle 8.14 and one with Maven 3.9, both with Kotlin 2.2.21, left the compiler and what it needs in the local cache. |
| How wide a range can one extractor support? | A narrow one. Kotlin 2.0 and 2.1 need a build of the plugin each. Three more builds, with small changes to its source, worked with all 13 releases from 2.2.0 to 2.5.0: one for 2.2.0 to 2.3.10, one for 2.3.20 and 2.3.21, and one for 2.4.0 to 2.5.0. |
| Does `javac` get usable types without a build? | Yes, in a small example with Kotlin 2.0.21 and 2.4.0. Three unresolved names in the Kotlin code did not matter. The Java code, which has the forms of [[ISS-087-java-loses-common-references-to-kotlin-declarations]], went from 11 errors to 0. |
| How much slower is a scan? | The compiler took 18 seconds for OkHttp 4.12.0, today's whole scan 1.5 seconds. A project with one file took 2.5 to 3 seconds. The maintainer accepted this on 2026-12-24. |
| Can one run scan several modules? | Yes. The compiler's option `-Xfragments` keeps the Kotlin code of each module apart. Kotlin classes with the same name in different modules then stay apart. Java classes are not assigned to their module. Without the option they get mixed up. One case stays wrong: when a module declares a class of its own with the name of a class in a module it uses, a call on a value of the other class is not resolved. |
| Does Kotlin see the Java code next to it? | Yes, in both directions and between modules, from the Java sources. |
| Do Multiplatform projects work? | In a small example, yes. `common`, `jvm` and `ios` folders become fragments. In `ios` only the uses of Apple's libraries and calls on their results stay unresolved, because the compiler for the JVM does not know them. |
| Are compiler plugins needed? | Only for code they generate. Without the serialization plugin, `Dto.serializer()` and calls on its result are unresolved, and all else works. With the project's plugin it is resolved. |
| Can the scan be faster? | Yes. With `-XX:TieredStopAtLevel=1` and an archive of the loaded classes (78 MB), the compiler took 12 instead of 18 seconds for OkHttp. |
| Do the links match those of today? | Mostly. In OkHttp, 2,164 of today's 2,429 links from a file to a member are the same. The compiler gives 343 more, mostly uses of properties. Most of the 265 others differ in how the trial names them, such as extension functions and top-level members: in a similar count, only 44 had no link from the same file to a member with the same simple name. |
| How do Java references to Kotlin appear when Kotlin is skipped? | As unresolved names, with the cause `other-errors`. |

Running the compiler without a plugin, into a temporary folder, worked the same way with all six versions from 2.0.21 to 2.4.0. It writes no class when the code has a single error, so it cannot replace the plugin.

> [!note] Open points
> A project on Kotlin 2.1 or older is scanned by name today. After the delivery its Kotlin code is skipped, and `check` then exits with code 2 ([[FR-145-report-the-gaps-of-a-scan-in-check]]). The release notes say so.
>
> Not tried: a complete Android or Multiplatform project, Java classes with the same name in several modules, compiler plugins other than the one for serialization, macOS and Windows, and the causes of the 265 links that differ.
>
> When a module has a class with the name of a class in a module it uses, valid Kotlin code can lose a call, and the compiler reports errors. The plan solves this or records it as a known limit, and says whether these errors count.
>
> Kotlin 2.5.0 is released and worked in the trial with the build for 2.4.0. The maintainer has not decided yet whether the range includes it.
>
> Each new Kotlin release can need another build of the extractor. How it is built for several versions is part of the plan ([[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]).
>
> The examples of the open Issues about analysis by name become test cases here. Until the delivery the built-in parser gets no new language rules. Each of those Issues is still decided on its own, also those about crashes.
>
> The delivery of this requirement updates the pages that describe today's behaviour:
>
> - [[FR-007-skip-a-language-whose-toolchain-is-missing]], [[FR-010-choose-the-toolchain-in-a-fixed-order]] and [[CC-002-extractor-contract]]: Kotlin stops the scan without its toolchain.
> - [[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]: a Kotlin project needs only a JDK.
> - [[FR-148-say-how-to-complete-a-scan]]: the meaning, message and advice of `toolchain-missing`, which then also covers versions outside the range and errors of Java that come from skipped Kotlin code, and the cause `java-kotlin-references`.
> - [[FR-108-build-depviewer-from-a-clone-like-a-release]], [[DN-001-developer-machine]], [[BB-011-jvm-extractor]] and [[CON-010-extractors-pin-their-dependencies]], with the root `AGENTS.md` and `docs/quick-start.md`: a build needs only Go and a JDK. If the extractor is built against the Kotlin compiler, it needs that too ([[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]).
