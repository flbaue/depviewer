---
id: FR-131
type: functional-requirement
title: "Keep classes with the same name in different source sets"
status: draft
created: 2026-12-22
updated: 2026-12-22
sources: ["[[SRC-058-findings-from-scanning-depviewer-with-itself]]"]
related: ["[[FR-099-keep-classes-with-the-same-name-in-different-modules]]", "[[ISS-029-source-sets-that-declare-one-class-share-one-node]]", "[[FR-004-analyse-kotlin-by-name]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-011-jvm-extractor]]", "[[BB-007-java-scanner]]", "[[BB-008-kotlin-scanner]]"]
priority: Should
lane: backbone
order:
goal: []
delivery: implemented
delivery-checked: "2026-12-22T03:15:33Z"
---

# Keep classes with the same name in different source sets

## Rationale

[[FR-117-scan-java-and-kotlin-files-outside-every-source-root]] makes every `src/<set>/{java,kotlin}` folder a source root of one module. Two sets often declare the same class: `debug` and `release` in an Android app, `expect` and `actual` in Kotlin Multiplatform. The model then shows one copy. In Java the other file stays empty and counts as a `duplicate class` error. In Kotlin the one node takes the members and dependencies of every copy, so a file shows dependencies its code does not have ([[QR-004-no-dependency-is-invented]]).

## Requirement

When source sets of one module declare a class with the same qualified name, in Java or Kotlin, every copy is in the model, in its own file, with its own members and dependencies. The copies count as no error. The same goes for the top-level functions, properties and type aliases of Kotlin.

A reference links to the copy in its own source set. From a set without a copy it is left out as ambiguous, as [[FR-099-keep-classes-with-the-same-name-in-different-modules]] does between modules. No build file is read to choose one. When FR-099 chooses a module that has several copies, this rule decides between them.

The copies share one type key and one fingerprint, so accepting a violation of the class in one set accepts the same one in the others. With `--classes` ([[FR-070-read-dependencies-from-compiled-classes]]), a compiled class goes to the source file it names. If several sets have a file of that name with the class, it goes to the one in the set its output folder names, `main` or `test`. If that set has none, the class is left out.

Persisted view keys keep their meaning ([[CON-006-persisted-view-keys-keep-their-meaning]]), and a module without such copies gives the same model as before.

## Acceptance criteria

- [ ] With a Java class `Config` in `app/src/debug/java` and in `app/src/release/java`, each with a member of its own, both are in the module `app`, each in its file with only its own member, and the scan counts no error.
- [ ] A class in `app/src/debug/java` that uses `Config` links to the copy in `debug`. A class in `app/src/main/java` that uses it links to neither copy.
- [ ] With the Kotlin class `Platform` as `expect` in `src/commonMain/kotlin` and as `actual` in `src/jvmMain/kotlin` and `src/jsMain/kotlin`, the model has three `Platform` types, and the file in `commonMain` shows no dependency that only the file in `jvmMain` has.
- [ ] In the same Kotlin project, a use of `Platform` in `src/jvmMain/kotlin` links to the copy in `jvmMain`, and a use in `src/jvmTest/kotlin`, which has no copy, links to none.
- [ ] In that project, an `expect fun`, an `expect val` and an `expect class` with an `actual typealias` have a declaration in every set that has one. Uses link as they do for `Platform`.
- [ ] With `--classes`, a compiled class in `target/classes` that `debug` and `release` declare in files of one name, but `main` does not, adds no dependency and changes none.
- [ ] The scan of `test/fixture-maven/` gives the same model as before.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.

> [!note] Decided
> The [[STK-004-maintainer]] decided on 2026-12-22 on Kotlin's functions, properties and type aliases, the shared key and fingerprint, `--classes`, and references from a set without a copy.
