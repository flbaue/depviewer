---
id: FR-099
type: functional-requirement
title: "Keep classes with the same name in different modules"
status: review
created: 2026-12-06
updated: 2026-12-24
sources: ["[[SRC-051-chat-dependencies-between-maven-modules]]", "[[SRC-054-chat-the-open-gaps-of-m5]]"]
related: ["[[FR-101-read-declared-module-dependencies-from-build-files]]", "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]", "[[FR-131-keep-classes-with-the-same-name-in-different-source-sets]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-011-jvm-extractor]]", "[[BB-007-java-scanner]]"]
priority: Should
lane: backbone
order: 15
goal: []
delivery: implemented
delivery-checked: "2026-12-24T20:45:00+00:00"
---

# Keep classes with the same name in different modules

## Rationale

The jvm extractor compiles all modules in one javac run. A class with the same qualified name in two modules is a `duplicate class` error. The copy in the module found later is missing from the model, and references to it link to the other copy, which can show a dependency between modules that the code does not have.

## Requirement

Both classes stay in the model, each in its module with its own dependencies. A reference links to the copy in its own module. Otherwise it links to a copy in a module it declares as a dependency, once [[FR-101-read-declared-module-dependencies-from-build-files]] is delivered. Where neither decides, the reference is left out as ambiguous. The same goes for Kotlin classes, and for a Kotlin and a Java class with one name ([[FR-052-analyse-kotlin-with-the-kotlin-compiler]]).

## Acceptance criteria

- [x] In a Maven fixture with `ex.util.Helper` in the modules `impl` and `app`, both types are in the model with their dependencies, a call from `app` links to the copy in `app`, and a call from `impl` links to the copy in `impl`.

- [x] With a Kotlin class in two modules, and with a Kotlin class in one and a Java class of that name in the other, all four types are in the model, and Java and Kotlin code of each module links to its own copy.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.

> [!note] Open points
> Accepted by the [[STK-004-maintainer]] on 2026-12-09: a project where k modules declare the same class compiles k+1 javac runs over all files, one after the other. Once [[FR-101-read-declared-module-dependencies-from-build-files]] reads the declared dependencies, it can limit each run to the modules it needs.
