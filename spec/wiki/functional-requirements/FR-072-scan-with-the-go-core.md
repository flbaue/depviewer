---
id: FR-072
type: functional-requirement
title: "Scan with the Go core"
status: accepted
created: 2026-11-28
updated: 2026-12-22
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-039-chat-grilling-the-direction-of-the-go-core-rewrite]]", "[[SRC-040-chat-decisions-on-the-fourth-review-of-the-go-core-capture]]", "[[SRC-041-chat-decisions-on-the-fifth-review-of-the-go-core-capture]]", "[[SRC-042-chat-decisions-while-building-the-first-slice-of-the-go-core]]", "[[SRC-043-chat-the-go-core-writes-the-same-data-not-the-same-bytes]]", "[[SRC-044-chat-decisions-on-removing-the-jdk-copies-of-fr-072]]", "[[SRC-049-chat-keep-files-small-enough-for-agents]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-071-ship-the-scanner-core-as-one-go-binary]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order: 16
goal: []
delivery: outdated
delivery-checked: "2026-12-06T13:08:41Z"
---

# Scan with the Go core

## Rationale

Slice 1 of [[FR-071-ship-the-scanner-core-as-one-go-binary]]: scanning is most of the core and what every other command builds on.

## Requirement

The Go core discovers modules ([[FR-002-find-modules-by-their-build-markers]]), chooses toolchains ([[FR-010-choose-the-toolchain-in-a-fixed-order]]), runs the extractors over the contract ([[CC-002-extractor-contract]]), merges their fragments and writes the model or the viewer ([[FR-009-write-the-viewer-or-the-model]]). It looks up each resource on its own: the viewer from `--template`, else the parts in `DEPVIEWER_HOME/viewer/` joined in name order ([[QR-013-hand-written-files-have-at-most-500-lines]]); each extractor from `DEPVIEWER_HOME/extractors/<language>`; [[BB-011-jvm-extractor]] from `DEPVIEWER_JVM_EXTRACTOR` (a jar or a classes folder), else `DEPVIEWER_HOME/build/depviewer-classes`. There is no default home. With `DEPVIEWER_HOME` unset, a plain `go build`, which embeds nothing, stops with an error that names `DEPVIEWER_HOME` when a scan needs a resource that has no other source. `--version`, `--help` and `check --model` work without one. It never looks in the current folder. [[FR-076-build-release-binaries-for-six-platforms]] adds the embedded files. It accepts the scan options of the Java core. Its messages may be worded differently ([[FR-071-ship-the-scanner-core-as-one-go-binary]]).

Four intended differences, because a Go binary has no JVM of its own:

- The Java candidates are `DEPVIEWER_JAVA`, the `java` on the `PATH` and `$JAVA_HOME/bin/java`, the last two recorded as `source: path`. A JDK reached both ways is tried once, as in the Java core. There is no "JDK that runs depviewer".
- The Go core finds the viewer and the jvm extractor by the lookup above, not in the current folder and on its own classpath.
- Heap and stack options for the jvm extractor come from `DEPVIEWER_JAVA_OPTS`, not from depviewer's own JVM. Every word of it, split at spaces, is passed before `-cp`. There is no quoting.
- `DEPVIEWER_JVM_EXTRACTOR` names the jvm extractor, where the Java core uses its own classpath. `scripts/check.sh` points it at the stand-in for the failing-extractor cases.

One more intended difference: the Go core reads fragments, `--describe` output and the JSON files of a project with `encoding/json` ([[DR-002-the-scanner-core-is-a-static-go-binary]]). JSON that only the Java core's own reader accepts, such as `+1`, `01`, `1e400`, an unknown escape or a raw tab in a string, is malformed for the Go core. The reason in a message about malformed JSON is worded differently, and a `package.json` that is malformed for the Go core names no module, so the module is named after its folder.

Where the Java core's result on odd input comes from the JDK, the Go core gives Go's result ([[FR-071-ship-the-scanner-core-as-one-go-binary]]):

- A number, list or object where a fragment, `--describe` or the `name` of a `package.json` has a string becomes its JSON text, such as `1` where the Java core writes `1.0`.
- In an extractor's output, each byte of malformed UTF-8 in a string becomes one U+FFFD, where the Java core writes one per broken sequence. The fragment kept with `DEPVIEWER_FRAGMENTS` holds the bytes the extractor printed. A control character other than a tab, a line feed or a carriage return around the `--describe` JSON makes it malformed.
- A `package.json` or `pubspec.yaml` that is not UTF-8 is read, where the Java core stops with exit 1.
- A module's files are ordered by the bytes of their paths, so a character above U+FFFF sorts after one from U+E000 to U+FFFF.
- An empty part inside or at the start of a dotted package, as in `a..b` or `.a`, makes no package, where the Java core makes one with an empty name.
- In a TypeScript file name and before `name:` in `pubspec.yaml`, only `\n` ends a line, not `\r`, U+0085, U+2028 or U+2029. A vertical tab after `name:` in `pubspec.yaml` and in the `artifactId` of a `pom.xml` is not white space.
- A number in the model, such as a line or a count, is capped to the 64-bit range, where the Java core caps it to the 32-bit range.
- A `PATH` entry with `..` after a symbolic link is resolved in the text. A program found through a relative entry runs from depviewer's working folder, also for `npm ci` and `dart pub get`, which the Java core starts from the extractor's folder.

A `pom.xml` that is not UTF-8 stays unread, as in the Java core, so the module keeps its folder's name and saved views keep their keys.

**Changed since delivery.** [[FR-108-build-depviewer-from-a-clone-like-a-release]] replaced the fallback `DEPVIEWER_HOME/build/depviewer-classes` for the jvm extractor with `DEPVIEWER_HOME/build/depviewer.jar`.

## Acceptance criteria

- [ ] On each project of the parity check, `-o x.json` gives the same data from both cores ([[FR-071-ship-the-scanner-core-as-one-go-binary]]).
- [ ] On each project of the parity check, `-o x.html` gives the same HTML from both cores, with the embedded JSON compared as data.
- [ ] A broken `DEPVIEWER_JAVA` is reported by both cores, which then try the next JDK and exit with the same code. A working override gives the same `analysis` from both cores.
- [ ] With no `java` on the `PATH` and `JAVA_HOME` naming a JDK 17, the Go core scans `test/fixture` with that JDK, recorded as `source: path`.
- [ ] With `DEPVIEWER_HOME` unset, a plain build stops with an error that names `DEPVIEWER_HOME` on a scan, and runs `--version` and `check --model <saved model> --rules test/fixture-architecture.json`.
- [ ] With working, different JDKs on the `PATH` and in `JAVA_HOME`, the Go core uses the one on the `PATH`. With a broken JDK reached both ways, it reports it once.
- [ ] With a broken `java` on the `PATH`, no `DEPVIEWER_JAVA` and no `JAVA_HOME`, the Go core reports it, then prints `Java/Kotlin: no supported JDK found for fixture`, exits 1 and writes no model.
- [ ] `DEPVIEWER_JAVA_OPTS="-Xmx300m -Xss4m -XX:+UseSerialGC"` puts these three words before `-cp` on the jvm extractor's command line.
- [ ] Each failing-extractor case of `scripts/check.sh`, run through `DEPVIEWER_JVM_EXTRACTOR`, gives the exit code the Java core gives for its stand-in.
- [ ] Every TypeScript and Dart toolchain case of `scripts/check.sh` (project, override, `PATH`, pinned, unsupported, the fake extractors) gives the same exit codes and `analysis` from both cores.
- [ ] `test/checks/contract.py` passes on the request and fragment of every extractor the Go core runs on the fixtures (`DEPVIEWER_FRAGMENTS`).

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
