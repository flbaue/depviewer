---
id: FR-075
type: functional-requirement
title: "Replace the Java core with the binary"
status: accepted
created: 2026-11-28
updated: 2026-12-22
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-039-chat-grilling-the-direction-of-the-go-core-rewrite]]", "[[SRC-040-chat-decisions-on-the-fourth-review-of-the-go-core-capture]]", "[[SRC-041-chat-decisions-on-the-fifth-review-of-the-go-core-capture]]", "[[SRC-049-chat-keep-files-small-enough-for-agents]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-071-ship-the-scanner-core-as-one-go-binary]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-001-depviewer-wrapper-script]]", "[[BB-002-scanner-core]]", "[[BB-011-jvm-extractor]]"]
priority: Should
lane: backbone
order: 20
goal: []
delivery: outdated
delivery-checked: "2026-12-06T13:08:41Z"
---

# Replace the Java core with the binary

## Rationale

Slice 5 of [[FR-071-ship-the-scanner-core-as-one-go-binary]]: users switch to the Go core only once it does everything the Java core does and a release binary exists ([[FR-076-build-release-binaries-for-six-platforms]]).

## Requirement

The Java core ([[BB-002-scanner-core]]) is deleted. The code the jvm extractor shares with it (`Model`, `Json`, parts of `DepScan` and `Toolchain`) moves into the extractor. The parity check is replaced by checks of the binary alone. [[QR-005-java-projects-scan-with-nothing-but-a-jdk]] and [[CON-001-the-scanner-core-needs-only-a-jdk-17]] are deprecated, and `AGENTS.md`, `README.md`, `docs/quick-start.md`, `docs/usage.md` and `docs/languages.md` describe the Go core instead of the Java core: a clone needs Go and a JDK, and the JDK order of [[FR-072-scan-with-the-go-core]]. The same PR updates the pages that rest on QR-005 or CON-001, among them [[CC-002-extractor-contract]], [[CC-005-spec-first-then-test-driven]], [[BB-001-depviewer-wrapper-script]], [[BB-011-jvm-extractor]], [[DN-002-jvm-process]], [[EIF-002-jdk]], [[FR-004-analyse-kotlin-by-name]], [[FR-007-skip-a-language-whose-toolchain-is-missing]] and [[SOL-003-zero-setup-and-small-enough-to-inspect]]. `scripts/check.sh` fails without Go from now on. `test/checks/SelectorCheck.java`, `AssignCheck.java` and `DecideCheck.java` are removed, and `viewer_decide.mjs` reads only the views the Go `DecideCheck` writes ([[FR-073-resolve-views-and-the-architecture-file-in-the-go-core]]). [[BB-001-depviewer-wrapper-script]] stays for contributors working in a clone: it compiles `src/depviewer/` to classes as today, runs `go build` into `build/` when a Go file changed, and runs the binary with `DEPVIEWER_HOME` set to the clone, so the binary uses the working tree's classes, `viewer/` and `extractors/` ([[FR-072-scan-with-the-go-core]]). No jar is built in a clone. Contributors need Go and a JDK.

**Changed since delivery.** [[FR-108-build-depviewer-from-a-clone-like-a-release]] removed the wrapper `./depviewer` and moved `src/depviewer/` to `extractors/jvm/src/depviewer/`.

## Acceptance criteria

- [x] `src/depviewer/` holds only the jvm extractor, no step of `scripts/check.sh` runs a Java core, and `scripts/check.sh` passes.
- [x] After a change to a Go file, `./depviewer` runs the rebuilt binary.
- [x] After a change to `viewer/`, `extractors/` or a file in `src/depviewer/`, `./depviewer` uses the changed file.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
