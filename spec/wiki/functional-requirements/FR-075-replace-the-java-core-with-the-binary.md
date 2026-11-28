---
id: FR-075
type: functional-requirement
title: "Replace the Java core with the binary"
status: draft
created: 2026-11-28
updated: 2026-11-28
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-071-ship-the-scanner-core-as-one-go-binary]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-001-depviewer-wrapper-script]]", "[[BB-002-scanner-core]]", "[[BB-011-jvm-extractor]]"]
priority: Should
release: unscheduled
lane: backbone
order: 20
goal: []
delivery:
delivery-checked:
---

# Replace the Java core with the binary

## Rationale

Slice 5 of [[FR-071-ship-the-scanner-core-as-one-go-binary]]: users switch to the Go core only once it does everything the Java core does and a release binary exists ([[FR-076-build-release-binaries-for-six-platforms]]).

## Requirement

The Java core ([[BB-002-scanner-core]]) is deleted. The code the jvm extractor shares with it (`Model`, `Json`, parts of `DepScan` and `Toolchain`) moves into the extractor. The parity check is replaced by checks of the binary alone. [[QR-005-java-projects-scan-with-nothing-but-a-jdk]] and [[CON-001-the-scanner-core-needs-only-a-jdk-17]] are deprecated, and `README.md`, `docs/quick-start.md` and `docs/usage.md` describe the download. [[BB-001-depviewer-wrapper-script]] stays for contributors working in a clone: when a file in `src/depviewer/` changed it rebuilds the jar of [[BB-011-jvm-extractor]] with `javac`, when that jar or a Go file changed it runs `go build` into `build/`, then it runs the binary. Contributors need Go and a JDK.

## Acceptance criteria

- [ ] `src/depviewer/` holds only the jvm extractor, no step of `scripts/check.sh` runs a Java core, and `scripts/check.sh` passes.
- [ ] After a change to a Go file, `./depviewer` runs the rebuilt binary.
- [ ] After a change to a file in `src/depviewer/`, `./depviewer` runs a binary with the rebuilt jar.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
