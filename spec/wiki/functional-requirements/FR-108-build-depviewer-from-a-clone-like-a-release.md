---
id: FR-108
type: functional-requirement
title: "Build depviewer from a clone like a release"
status: draft
created: 2026-12-09
updated: 2026-12-24
sources: ["[[SRC-055-chat-the-jvm-extractor-in-extractors-and-building-depviewer-yourself]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-071-ship-the-scanner-core-as-one-go-binary]]"]
building-blocks: ["[[BB-011-jvm-extractor]]", "[[BB-001-depviewer-wrapper-script]]", "[[BB-016-go-scanner-core]]", "[[BB-004-model-and-json-writer]]", "[[BB-005-json-reader]]", "[[BB-007-java-scanner]]", "[[BB-008-kotlin-scanner]]"]
priority: Should
lane: backbone
order: 7
goal: []
delivery: implemented
delivery-checked: "2026-12-24T20:45:00+00:00"
---

# Build depviewer from a clone like a release

## Rationale

Java and Kotlin should be analysed by an extractor laid out like the others, `src/` is left over from the Java core that [[FR-075-replace-the-java-core-with-the-binary]] removed, and since [[FR-076-build-release-binaries-for-six-platforms]] the release binary is the way to use depviewer. Building it yourself stays possible and documented.

## Requirement

The sources of [[BB-011-jvm-extractor]] move from `src/depviewer/` to `extractors/jvm/src/depviewer/`. The Java package stays `depviewer`, and the root `src/` is deleted. The compiled jar stays at `build/depviewer.jar`, in a clone as in the cache folder of [[FR-076-build-release-binaries-for-six-platforms]].

The `depviewer` wrapper script is deleted. A new `scripts/build.sh`, without arguments, builds `build/depviewer.jar` from `extractors/jvm/` and then `build/depviewer`, a build with the tag `release` for this machine. This replaces three statements of delivered pages: the wrapper stays for contributors and no jar is built in a clone ([[FR-075-replace-the-java-core-with-the-binary]]), and only CI uses the tag `release` ([[FR-076-build-release-binaries-for-six-platforms]]). `scripts/build-binaries.sh` takes the jar step from it, and still stops without a JDK, so a release always embeds the jar.

The part of the extractor for Kotlin is built against three Kotlin compilers ([[FR-052-analyse-kotlin-with-the-kotlin-compiler]]), which the first build downloads into `build/tools`, pinned with their SHA-256. Without the network `scripts/build.sh` prints a note and builds a binary that skips Kotlin code, and `scripts/build-binaries.sh` stops.

Without `javac` on the `PATH` and in `JAVA_HOME`, `scripts/build.sh` prints a note and builds `build/depviewer` with everything [[FR-076-build-release-binaries-for-six-platforms]] embeds except the jar. That binary scans projects without Java and Kotlin. On a project with Java or Kotlin it fails like a missing JDK ([[FR-007-skip-a-language-whose-toolchain-is-missing]], [[CC-002-extractor-contract]]), with an error that says this build has no jvm extractor.

`DEPVIEWER_HOME` and `DEPVIEWER_JVM_EXTRACTOR` stay. In the lookup of [[FR-072-scan-with-the-go-core]] the fallback for the jvm extractor becomes `DEPVIEWER_HOME/build/depviewer.jar` instead of `build/depviewer-classes`. `scripts/check.sh` uses `build/depviewer`, keeps a plain `go build` where a check needs one, and keeps compiling the extractor with `-Xlint:all -Werror`, so it still needs a JDK.

`README.md` and `docs/quick-start.md` offer only the release binary for use. A section "Build it yourself" in `docs/quick-start.md`, and `CONTRIBUTING.md`, describe `scripts/build.sh`: Go 1.27.4+, and a JDK 17+ for Java and Kotlin and for `scripts/check.sh`. Every mention of the wrapper, `./depviewer`, `src/depviewer/` and `build/depviewer-classes` is updated, in docs, scripts, messages, `AGENTS.md` and the wiki pages [[BB-001-depviewer-wrapper-script]] (to `outdated`), [[BB-004-model-and-json-writer]], [[BB-005-json-reader]], [[BB-007-java-scanner]], [[BB-008-kotlin-scanner]], [[BB-011-jvm-extractor]], [[BB-016-go-scanner-core]], [[DN-001-developer-machine]], [[DN-006-ci-runner]], [[RS-004-draw-groups-in-the-viewer-and-share-them]], [[EIF-002-jdk]] and [[CC-002-extractor-contract]].

## Acceptance criteria

- [x] `src/` and the `depviewer` script are gone, the jvm extractor's sources are in `extractors/jvm/src/depviewer/`, and `scripts/check.sh` passes.
- [x] With Go and a JDK 17+, `scripts/build.sh` writes `build/depviewer`, which, copied outside the clone with no `DEPVIEWER_HOME`, scans `test/fixture`.
- [x] Built with no `javac` on the `PATH` and `JAVA_HOME` unset, `build/depviewer` scans `test/fixture-ts`. With a JDK 17 on the `PATH`, its scan of `test/fixture` exits 1, writes no model and names the missing jvm extractor, and its `check` of `test/fixture` exits 2.
- [x] Without a JDK, or without the Kotlin compilers, `scripts/build-binaries.sh` exits non-zero and writes no binary.
- [x] A Java-only project scans to the same JSON, apart from `generated`, with the binary built before and after the move ([[QR-006-internal-refactors-do-not-change-the-output]]).
- [x] A plain `go build` with `DEPVIEWER_HOME` set to a clone after `scripts/build.sh` uses `build/depviewer.jar` and the clone's `viewer/` and `extractors/`. With `DEPVIEWER_JVM_EXTRACTOR` set to a jar, it uses that jar.
- [x] The commands of "Build it yourself" run as written, and no doc, script or message names `./depviewer`, `src/depviewer/` or `build/depviewer-classes`.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
