---
id: FR-072
type: functional-requirement
title: "Scan with the Go core"
status: draft
created: 2026-11-28
updated: 2026-11-28
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-071-ship-the-scanner-core-as-one-go-binary]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
release: unscheduled
lane: backbone
order: 16
goal: []
delivery:
delivery-checked:
---

# Scan with the Go core

## Rationale

Slice 1 of [[FR-071-ship-the-scanner-core-as-one-go-binary]]: scanning is most of the core and what every other command builds on.

## Requirement

The Go core discovers modules ([[FR-002-find-modules-by-their-build-markers]]), chooses toolchains ([[FR-010-choose-the-toolchain-in-a-fixed-order]]), runs the extractors over the contract ([[CC-002-extractor-contract]]), merges their fragments and writes the model or the viewer ([[FR-009-write-the-viewer-or-the-model]]). It finds the classes of [[BB-011-jvm-extractor]] in `build/`, `viewer.html` and `extractors/` in the folder `DEPVIEWER_HOME` names, like the Java core. It accepts the scan options of the Java core and prints the same messages during a scan.

Three intended differences, because a Go binary has no JVM of its own:

- The Java candidates are `DEPVIEWER_JAVA` and the `java` on the `PATH`. There is no "JDK that runs depviewer".
- Heap and stack options for the jvm extractor come from `DEPVIEWER_JAVA_OPTS`, split at spaces, not from depviewer's own JVM.
- `DEPVIEWER_JVM_EXTRACTOR=<jar>` replaces the jvm extractor, for tests only. `scripts/check.sh` uses it for the failing-extractor cases instead of a stand-in on the Java classpath.

## Acceptance criteria

- [ ] On each project of the parity check, `-o x.json` gives the same JSON from both cores, ignoring only `generated`.
- [ ] On each project of the parity check, `-o x.html` gives the same HTML from both cores apart from `generated`.
- [ ] A broken `DEPVIEWER_JAVA` and a working override give the same messages, exit codes and `analysis` from both cores.
- [ ] With a broken `java` on the `PATH` and no `DEPVIEWER_JAVA`, the Go core reports it, then prints `Java/Kotlin: no supported JDK found for fixture`, exits 1 and writes no model.
- [ ] `DEPVIEWER_JAVA_OPTS="-Xmx300m -Xss4m"` reaches the jvm extractor's command line.
- [ ] Each failing-extractor case of `scripts/check.sh`, run through `DEPVIEWER_JVM_EXTRACTOR`, gives the message and exit code the Java core gives for its stand-in.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
