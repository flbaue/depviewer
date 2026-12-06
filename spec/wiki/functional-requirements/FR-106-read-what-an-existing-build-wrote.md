---
id: FR-106
type: functional-requirement
title: "Read what an existing build wrote"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]", "[[FR-070-read-dependencies-from-compiled-classes]]", "[[FR-105-run-the-projects-build-only-when-trusted]]"]
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-011-jvm-extractor]]"]
priority: Could
release: m5-scan-precision
lane: backbone
order: 17
goal: []
delivery:
delivery-checked:
---

# Read what an existing build wrote

## Rationale

A build that already ran gives part of the precision of [[FR-105-run-the-projects-build-only-when-trusted]] without running any code of the project. [[FR-008-resolve-library-types-from-the-classpath]] already reads `target/dependency/*.jar`, `lib/` and `libs/`.

## Requirement

Without running a build, the scan reads a classpath file that the build wrote (for example the output of `mvn dependency:build-classpath`) as if passed with `--cp`. Compiled classes are [[FR-070-read-dependencies-from-compiled-classes]].

## Acceptance criteria

- [ ] On the fixture with a classpath file that names a jar, the library types of that jar resolve as they do with `--cp`.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.

> [!note] Open points
> Where the scan finds the classpath file, and whether a Gradle model counts.
