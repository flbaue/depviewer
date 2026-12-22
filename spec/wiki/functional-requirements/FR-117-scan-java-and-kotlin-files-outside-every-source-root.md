---
id: FR-117
type: functional-requirement
title: "Scan Java and Kotlin files outside every source root"
status: draft
created: 2026-12-10
updated: 2026-12-22
sources: ["[[SRC-058-findings-from-scanning-depviewer-with-itself]]"]
related: ["[[ISS-029-source-sets-that-declare-one-class-share-one-node]]", "[[ISS-023-renaming-a-plain-source-root-s-module-without-a-migration-br]]", "[[ISS-026-entity-domain-terms-lack-their-blocks-and-four-concepts-have]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order:
goal: []
delivery: outdated
delivery-checked: "2026-12-22T00:52:31Z"
---

# Scan Java and Kotlin files outside every source root

## Rationale

Discovery scans a folder as one plain source root only when no `src/{main,test}/{java,kotlin}` folder exists anywhere below it. In depviewer's repository one fixture's `src/main/java` was enough to drop the 14 files of `extractors/jvm/src/`, and with them 2,623 dependencies, without a message.

This changed [[FR-002-find-modules-by-their-build-markers]].

## Requirement

Every `src/<set>/{java,kotlin}` folder is a source root of its project, not only `main` and `test`. It carries the test flag when the set's name contains `test` or `Test`, as in `integrationTest`, `testFixtures` and `androidTest`. Sets other than `main` and `test` count only when their `src` folder is the scanned folder or lies below it, so the folder `java` of a clone at `~/src/shop` is no source set.

`.java` and `.kt` files outside every such folder are scanned too, unless they lie in a folder discovery skips, in a resource folder `src/<name>/resources` of a project that has any `src/<set>/{java,kotlin}` folder, or in something [[FR-116-exclude-folders-from-a-scan]] excludes. They form plain source roots, one per root folder their package clauses give ([[FR-118-name-a-plain-source-roots-module-after-its-project-folder]]). The scan prints one note per plain root found this way, with its folder and number of files, but none in a tree where it finds no `src/<set>/{java,kotlin}` folder.

A tree without any `src/<set>/{java,kotlin}` folder scans the same files as before.

**Changed since delivery.** The number of files in criterion 2 is that of the day it was built. The Kotlin scanner has been split into more files since.

## Acceptance criteria

- [ ] A tree with `app/src/main/java/a/A.java` and `tools/gen/src/g/Gen.java` (`package g`) gives the modules `app` and `gen`, and the scan prints a note naming `tools/gen/src` with 1 file.
- [ ] `depviewer --no-tests .` on depviewer's repository, whose fixtures hold `src/main/java` folders, has the 14 files of `extractors/jvm/src/` in the module `jvm`.
- [ ] With `--exclude tools`, the first tree gives only `app` and prints no note.
- [ ] `app/src/integrationTest/java/a/ItA.java` is in the module `app` with the test flag, and `--no-tests` leaves it out.
- [ ] Next to `app/src/main/java/a/A.java`, `app/src/test/resources/fixtures/Broken.java` is not in the model, and `api/com/example/resources/UserResource.java` with `package com.example.resources` is.
- [ ] A tree without `src/<set>/{java,kotlin}` folders that holds `tool/src/acme/resources/Loader.java` with `package acme.resources` has `Loader.java` in the model.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
