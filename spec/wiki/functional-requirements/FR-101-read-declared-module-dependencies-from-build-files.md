---
id: FR-101
type: functional-requirement
title: "Read declared module dependencies from build files"
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-051-chat-dependencies-between-maven-modules]]"]
related: ["[[FR-099-keep-classes-with-the-same-name-in-different-modules]]"]
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-100-compare-declared-and-used-module-dependencies]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: unscheduled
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

The core reads, between modules of the scan, the dependencies that `pom.xml`, `build.gradle(.kts)`, `package.json` and `pubspec.yaml` declare, without running a build tool, and records them in the model.

## Acceptance criteria

- [ ] In a Maven fixture where `app` declares `api`, the model records `app -> api` and nothing for `impl`.

## Hierarchy

- **Parent:** [[FR-100-compare-declared-and-used-module-dependencies]]
- **Children:** none.
