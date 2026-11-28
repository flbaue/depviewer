---
id: FR-071
type: functional-requirement
title: "Ship the scanner core as one Go binary"
status: draft
created: 2026-11-28
updated: 2026-11-28
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]"]
related: ["[[DR-002-the-scanner-core-is-a-static-go-binary]]", "[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]"]
tags: [functional-requirement]
notation: prose
level: feature
parent: []
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
release: unscheduled
lane: backbone
order: 15
goal: []
delivery:
delivery-checked:
---

# Ship the scanner core as one Go binary

## Rationale

Today every user needs a JDK, also one who only scans Dart or TypeScript. [[DR-002-the-scanner-core-is-a-static-go-binary]] moves the core to Go so that a project scans with the depviewer binary and its own toolchain ([[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]).

## Requirement

The Go core ([[BB-016-go-scanner-core]]) replaces the Java core in five slices, one per child, each a PR of its own. The Go core grows beside the Java core. `scripts/check.sh` runs both and fails on any difference, so slices 1 to 3 change nothing for users. Slice 4 switches users to the binary and deletes the Java core in the same PR.

The parity check compares the JSON of both cores, ignoring `generated` and `analysis`, on `test/fixture`, `test/fixture-ts`, `test/fixture-ts-mono`, `test/fixture-dart` and depviewer's own `src/`.

From its first commit the Go core meets [[QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10]] and [[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]].

## Hierarchy

- **Parent:** none.
- **Children:** see `parent:` backlinks, in slice order: [[FR-072-scan-with-the-go-core]], [[FR-073-resolve-views-and-the-architecture-file-in-the-go-core]], [[FR-074-run-check-in-the-go-core]], [[FR-075-replace-the-wrapper-and-the-java-core-with-the-binary]], [[FR-076-build-release-binaries-for-six-platforms]].
