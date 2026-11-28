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
order: 19
goal: []
delivery:
delivery-checked:
---

# Replace the Java core with the binary

## Rationale

Slice 4 of [[FR-071-ship-the-scanner-core-as-one-go-binary]]: users switch to the Go core only once it does everything the Java core does.

## Requirement

The binary embeds `viewer.html` and a jar of [[BB-011-jvm-extractor]] compiled for Java 17, and runs that jar with the project's JDK. The Java core ([[BB-002-scanner-core]]) is deleted. The code the jvm extractor shares with it (`Model`, `Json`, parts of `DepScan` and `Toolchain`) moves into the extractor. The parity check is replaced by checks of the binary alone. [[BB-001-depviewer-wrapper-script]] stays for contributors working in a clone: it runs `go build` into `build/` when a Go file changed, then runs the binary.

## Acceptance criteria

- [ ] A Dart or TypeScript fixture scans with the binary on a machine with no JDK.
- [ ] `test/fixture` scans with the binary and a JDK 17, with no compile step on first use.
- [ ] `src/depviewer/` holds only the jvm extractor, and `scripts/check.sh` passes.
- [ ] After a change to a Go file, `./depviewer` runs the rebuilt binary.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
