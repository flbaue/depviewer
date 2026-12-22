---
id: FR-071
type: functional-requirement
title: "Ship the scanner core as one Go binary"
status: review
created: 2026-11-28
updated: 2026-12-22
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-039-chat-grilling-the-direction-of-the-go-core-rewrite]]", "[[SRC-040-chat-decisions-on-the-fourth-review-of-the-go-core-capture]]", "[[SRC-041-chat-decisions-on-the-fifth-review-of-the-go-core-capture]]", "[[SRC-043-chat-the-go-core-writes-the-same-data-not-the-same-bytes]]"]
related: ["[[DR-002-the-scanner-core-is-a-static-go-binary]]", "[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]", "[[BB-016-go-scanner-core]]", "[[ISS-020-delivered-requirements-still-state-what-later-requirements-c]]"]
tags: [functional-requirement]
stereotype: prose
level: feature
parent: []
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order: 15
goal: []
delivery:
delivery-checked:
---

# Ship the scanner core as one Go binary

## Rationale

Before the Go core, every user needed a JDK, also one who only scanned Dart or TypeScript. Users of every language count equally, and more non-JVM languages are planned ([[FR-051-analyse-more-languages]]). [[DR-002-the-scanner-core-is-a-static-go-binary]] moves the core to Go so that a project scans with the depviewer binary and its own toolchain ([[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]).

## Requirement

The Go core ([[BB-016-go-scanner-core]]) replaces the Java core in five slices, one per child, each a PR of its own. The Go core grows beside the Java core, in a module with `go.mod` at the repository root, the code in `cmd/depviewer/` and `internal/`, and only the embedded files' declaration at the root ([[FR-076-build-release-binaries-for-six-platforms]]). Go fixtures and the Go extractor ([[FR-053-analyse-go]]) have their own `go.mod`, so they stay outside the core's module and its checks. [[FR-053-analyse-go]] says how the extractor ships. `scripts/check.sh` runs both and fails on any difference in data or exit code, so slices 1 to 4 change nothing for users of the wrapper. Until slice 5, `check.sh` skips the Go steps with a note when Go is missing. From slice 5 it fails without Go. CI never skips them. Slice 4 publishes release binaries of the Go core. Slice 5 switches the wrapper to the binary and deletes the Java core in the same PR, so users can download a binary before the Java core is gone.

The parity check compares the data and the exit code of both cores, ignoring only `generated`, on `test/fixture`, `test/fixture-ts`, `test/fixture-ts-mono`, `test/fixture-dart` and depviewer's own `src/`. It parses the JSON, and the JSON embedded in the HTML, so key order, white space and number format (`1.0E7` or `10000000`) do not count. The wording of messages may differ. For the switch from the Java core to the Go core, this replaces the identical JSON of [[QR-006-internal-refactors-do-not-change-the-output]]. The cases [[FR-072-scan-with-the-go-core]] lists as intended differences are checked on the Go core alone. The parity check ended when [[FR-075-replace-the-java-core-with-the-binary]] deleted the Java core. The criteria of the slices that name both cores record how each slice was delivered.

The Go core does not copy JDK behaviour to match the Java core. Where the Java core's result on odd input comes from the JDK, such as an emoji in a glob or `package:**.**`, the Go core gives Go's result, and its unit tests check it. The parity check compares data on the fixtures and on valid architecture files without such input, and the exit code also on invalid ones.

From its first commit the Go core meets [[QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10]] and [[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]].

## Hierarchy

- **Parent:** none.
- **Children:** see `parent:` backlinks, in slice order, then the later change to the build in a clone: [[FR-072-scan-with-the-go-core]], [[FR-073-resolve-views-and-the-architecture-file-in-the-go-core]], [[FR-074-run-check-in-the-go-core]], [[FR-076-build-release-binaries-for-six-platforms]], [[FR-075-replace-the-java-core-with-the-binary]], [[FR-108-build-depviewer-from-a-clone-like-a-release]].
