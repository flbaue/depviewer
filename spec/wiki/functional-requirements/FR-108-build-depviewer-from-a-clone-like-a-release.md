---
id: FR-108
type: functional-requirement
title: "Build depviewer from a clone like a release"
status: draft
created: 2026-12-09
updated: 2026-12-09
sources: ["[[SRC-055-chat-the-jvm-extractor-in-extractors-and-building-depviewer-yourself]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-071-ship-the-scanner-core-as-one-go-binary]]"]
building-blocks: ["[[BB-011-jvm-extractor]]", "[[BB-001-depviewer-wrapper-script]]", "[[BB-016-go-scanner-core]]"]
priority: Should
release: m6-easy-start
lane: backbone
order: 7
goal: []
delivery:
delivery-checked:
---

# Build depviewer from a clone like a release

## Rationale

Since [[FR-076-build-release-binaries-for-six-platforms]] users download the binary, but a clone still runs through the wrapper script ([[BB-001-depviewer-wrapper-script]]), and the jvm extractor sits in `src/depviewer/` instead of next to the other extractors. Two ways to run depviewer means `scripts/check.sh` does not test what users get.

## Requirement

The sources of [[BB-011-jvm-extractor]] move from `src/depviewer/` to `extractors/jvm/src/depviewer/`. The Java package stays `depviewer`, and the root `src/` is deleted.

The `depviewer` wrapper script is deleted. This replaces the statement of [[FR-075-replace-the-java-core-with-the-binary]] that it stays for contributors. A new `scripts/build.sh`, without arguments, builds `build/depviewer.jar` from `extractors/jvm/` and then `build/depviewer`, a release build for this machine that embeds what [[FR-076-build-release-binaries-for-six-platforms]] lists. `scripts/build-binaries.sh` takes the jar step from it. `scripts/check.sh` builds and runs `build/depviewer`.

Without a JDK, `scripts/build.sh` prints a note and builds `build/depviewer` without the jar. That binary scans projects without Java and Kotlin. On a project with Java or Kotlin it stops with an error that says this build has no jvm extractor, as for a missing JDK ([[FR-007-skip-a-language-whose-toolchain-is-missing]]).

`DEPVIEWER_HOME` and `DEPVIEWER_JVM_EXTRACTOR` stay. The fallback for the jvm extractor in the lookup of [[FR-072-scan-with-the-go-core]] becomes `DEPVIEWER_HOME/build/depviewer.jar` instead of `build/depviewer-classes`.

`README.md` and `docs/quick-start.md` offer only the release binary for use. A section "Build it yourself" in `docs/quick-start.md`, and `CONTRIBUTING.md`, describe `scripts/build.sh`: Go 1.27.4+, and a JDK 17+ only for Java and Kotlin. `AGENTS.md` and `docs/usage.md` drop the wrapper.

## Acceptance criteria

- [ ] `src/` and the `depviewer` script are gone, the jvm extractor's sources are in `extractors/jvm/src/depviewer/`, and `scripts/check.sh` passes.
- [ ] With Go and a JDK 17+, `scripts/build.sh` writes `build/depviewer`, which, copied outside the clone with no `DEPVIEWER_HOME`, scans `test/fixture`.
- [ ] With Go and no JDK on the `PATH`, `scripts/build.sh` writes `build/depviewer`, which scans `test/fixture-ts`, and on `test/fixture` stops with an error that names the missing jvm extractor.
- [ ] A Java-only project scans to the same JSON, apart from `generated`, with the binary built before and after the move ([[QR-006-internal-refactors-do-not-change-the-output]]).
- [ ] With `DEPVIEWER_HOME` set to a clone after `scripts/build.sh`, an unembedded build uses `build/depviewer.jar` and the clone's `viewer/` and `extractors/`.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
