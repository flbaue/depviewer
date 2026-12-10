---
id: FR-106
type: functional-requirement
title: "Read what an existing build wrote"
status: review
created: 2026-12-06
updated: 2026-12-09
sources: ["[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]", "[[FR-070-read-dependencies-from-compiled-classes]]", "[[FR-105-run-the-projects-build-only-when-trusted]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-011-jvm-extractor]]", "[[BB-007-java-scanner]]"]
priority: Could
release: delivered
lane: backbone
order: 17
goal: []
delivery: implemented
delivery-checked: "2026-12-09T08:32:37Z"
---

# Read what an existing build wrote

## Rationale

A build that already ran gives part of the precision of [[FR-105-run-the-projects-build-only-when-trusted]] without running any code of the project. [[FR-008-resolve-library-types-from-the-classpath]] already reads `target/dependency/*.jar`, `lib/` and `libs/`.

## Requirement

Without running a build, the scan reads the classpath file `target/classpath.txt` of each module, as `mvn dependency:build-classpath -Dmdep.outputFile=target/classpath.txt` writes it, as if passed with `--cp`. Its entries are separated by the path separator or by lines, and a relative entry is taken from the module's folder. A Gradle model does not count. Compiled classes are [[FR-070-read-dependencies-from-compiled-classes]].

## Acceptance criteria

- [x] On the fixture with a classpath file that names a jar, the library types of that jar resolve as they do with `--cp`.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.

> [!note] Open points
> Decided by the [[STK-004-maintainer]] on 2026-12-09: the file is `target/classpath.txt` of each module, found like `target/dependency`, and a Gradle model does not count.
