---
id: FR-101
type: functional-requirement
title: "Read declared module dependencies from build files"
status: draft
created: 2026-12-06
updated: 2026-12-09
sources: ["[[SRC-051-chat-dependencies-between-maven-modules]]", "[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]", "[[SRC-054-chat-the-open-gaps-of-m5]]"]
related: ["[[FR-099-keep-classes-with-the-same-name-in-different-modules]]", "[[FR-105-run-the-projects-build-only-when-trusted]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-100-compare-declared-and-used-module-dependencies]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: m9-build-and-speed
lane: backbone
order: 1
goal: []
delivery:
delivery-checked:
---

# Read declared module dependencies from build files

## Rationale

Comparing needs the declared dependencies between the modules of a scan in the model.

## Requirement

The core reads, between modules of the scan, the dependencies that `pom.xml`, `build.gradle(.kts)`, `package.json` and `pubspec.yaml` declare, and records them in the model. It reads the build files as text and marks the Gradle part as approximate in the provenance, and runs the build tool only with `--trust-project` ([[FR-105-run-the-projects-build-only-when-trusted]]).

## Acceptance criteria

- [ ] In a Maven fixture where `impl` declares `api` and `app` declares nothing, the model records `impl -> api` and no dependency of `app`.
- [ ] When two modules declare a class with the same name ([[FR-099-keep-classes-with-the-same-name-in-different-modules]]), each javac run compiles only the files of the modules it scans and of the modules these depend on, directly or transitively, not all files.

## Hierarchy

- **Parent:** [[FR-100-compare-declared-and-used-module-dependencies]]
- **Children:** none.
