---
id: BB-011
type: building-block
title: jvm extractor
status: review
created: 2026-11-27
updated: 2026-11-28
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-029-github-issue-13-move-java-and-kotlin-into-a-jvm-extractor-behind-the-contract]]", "[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-039-chat-grilling-the-direction-of-the-go-core-rewrite]]", "[[SRC-040-chat-decisions-on-the-fourth-review-of-the-go-core-capture]]"]
related: ["[[ISS-006-how-is-the-projects-kotlin-version-read-without-running-gradle]]", "[[ISS-008-moving-java-and-kotlin-into-the-jvm-extractor-can-change-the-output]]"]
tags: [building-block]
parent: "[[CTX-001-depviewer-context]]"
drivers: ["[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[QR-006-internal-refactors-do-not-change-the-output]]", "[[CON-001-the-scanner-core-needs-only-a-jdk-17]]"]
decisions: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[DR-002-the-scanner-core-is-a-static-go-binary]]"]
uses: ["[[BB-007-java-scanner]]", "[[BB-008-kotlin-scanner]]", "[[BB-004-model-and-json-writer]]", "[[EIF-002-jdk]]"]
location:
state: current
superseded-by:
---

# jvm extractor

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

Extractor for Java and Kotlin, written in Java, needing only the JDK: `JvmExtractor`, run by [[BB-006-toolchain-runner]] in its own process with the JDK chosen like any toolchain: `DEPVIEWER_JAVA` (`source: override`), else `java` on the `PATH`, else the JDK that runs depviewer (both `source: path`; the wrapper finds that one on the `PATH` too). Its classes are compiled for Java 17, and the heap and stack options depviewer was started with are passed on. The Go core passes `DEPVIEWER_JAVA_OPTS` instead and finds no JDK of its own ([[FR-072-scan-with-the-go-core]]). Unlike the other extractors it is required: when it cannot run or fails, the scan stops ([[CC-002-extractor-contract]]). It runs [[BB-007-java-scanner]] and [[BB-008-kotlin-scanner]] behind the contract of [[CC-002-extractor-contract]], so Java and Kotlin still link in one run, and prints the model it built in its own order, so the output did not change ([[QR-006-internal-refactors-do-not-change-the-output]]). Its sources stay in `src/depviewer/`. After [[FR-075-replace-the-java-core-with-the-binary]] they are all that is left there. Later uses the Kotlin compiler for exact Kotlin ([[FR-052-analyse-kotlin-with-the-kotlin-compiler]]). With the [[BB-016-go-scanner-core]] it ships as a jar compiled for Java 17, embedded in the binary and run with the chosen JDK. The name-based Kotlin parser stays in it ([[DR-002-the-scanner-core-is-a-static-go-binary]]).

## Interfaces

- **Provides:** the extractor contract, `--describe`.
- **Needs:** [[EIF-002-jdk]], later the Kotlin compiler.

## Quality / Performance

Java- and Kotlin-only scans produce identical JSON before and after the move ([[QR-006-internal-refactors-do-not-change-the-output]]).

## Open issues

None. The move is guarded by [[QR-006-internal-refactors-do-not-change-the-output]] ([[ISS-008-moving-java-and-kotlin-into-the-jvm-extractor-can-change-the-output]]), and the Kotlin version is read as [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] says ([[ISS-006-how-is-the-projects-kotlin-version-read-without-running-gradle]]).
