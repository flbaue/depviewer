---
id: BB-011
type: building-block
title: jvm extractor
status: review
created: 2026-11-27
updated: 2026-12-26
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-029-github-issue-13-move-java-and-kotlin-into-a-jvm-extractor-behind-the-contract]]", "[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-039-chat-grilling-the-direction-of-the-go-core-rewrite]]", "[[SRC-040-chat-decisions-on-the-fourth-review-of-the-go-core-capture]]", "[[SRC-055-chat-the-jvm-extractor-in-extractors-and-building-depviewer-yourself]]"]
related: ["[[ISS-006-how-is-the-projects-kotlin-version-read-without-running-gradle]]", "[[ISS-008-moving-java-and-kotlin-into-the-jvm-extractor-can-change-the-output]]", "[[ISS-099-a-corrupt-class-file-may-stop-a-scan-with-classes]]", "[[ISS-186-pages-still-describe-kotlin-as-it-was-before-the-compiler]]", "[[ISS-191-fragment-silently-drops-nodes-with-unexpected-parents]]", "[[ISS-192-kotlin-row-parsing-breaks-on-paths-containing-at]]", "[[ISS-193-kotlin-compiler-version-range-regex-inconsistent-with-build]]", "[[ISS-194-jvm-extractor-catches-only-failed-exception]]", "[[ISS-195-classmode-innermost-tie-breaking-drops-references]]", "[[ISS-196-kotlin-facade-name-reimplementation-may-diverge]]", "[[ISS-197-java-scanner-skips-children-of-generated-classes]]", "[[ISS-198-kotlin-head-parser-may-miss-new-modifiers]]", "[[ISS-215-release-build-downloads-kotlin-compilers-supply-chain]]"]
tags: [building-block]
parent: "[[CTX-001-depviewer-context]]"
drivers: ["[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[QR-006-internal-refactors-do-not-change-the-output]]", "[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]"]
decisions: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[DR-002-the-scanner-core-is-a-static-go-binary]]", "[[DR-004-kotlin-is-analysed-by-the-project-s-kotlin-compiler]]"]
uses: ["[[BB-007-java-scanner]]", "[[BB-008-kotlin-scanner]]", "[[BB-004-model-and-json-writer]]", "[[BB-005-json-reader]]", "[[EIF-002-jdk]]"]
location: extractors/jvm/
state: current
superseded-by:
---

# jvm extractor

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

Extractor for Java and Kotlin, written in Java, with a plugin for the Kotlin compiler written in Kotlin ([[FR-052-analyse-kotlin-with-the-kotlin-compiler]]). Java needs only the JDK, Kotlin also a Kotlin compiler 2.2 to 2.5, which it loads into its own process. The plugin is in `extractors/jvm/kotlin/`, compiled once for each of three groups of versions. The entry point is `JvmExtractor`, run by [[BB-016-go-scanner-core]] in its own process with the JDK chosen like any toolchain: `DEPVIEWER_JAVA` (`source: override`), else `java` on the `PATH`, else `$JAVA_HOME/bin/java` (both `source: path`), with the options of `DEPVIEWER_JAVA_OPTS` ([[FR-072-scan-with-the-go-core]]). Its classes are compiled for Java 17. javac runs the annotation processors on the classpath, which write into a temporary folder, and repeats a run without them when one crashes ([[FR-147-use-the-project-s-toolchain-on-every-scan]]). Unlike the other extractors it is required: when it cannot run or fails, the scan stops ([[CC-002-extractor-contract]]). It runs [[BB-007-java-scanner]] and [[BB-008-kotlin-scanner]], with `--classes` also `ClassFiles` and `ClassMode`, which read compiled classes ([[FR-070-read-dependencies-from-compiled-classes]]), behind the contract of [[CC-002-extractor-contract]], so Java and Kotlin still link in one run, and prints the model it built ([[BB-004-model-and-json-writer]]) in its own order, so the output did not change ([[QR-006-internal-refactors-do-not-change-the-output]]). Its sources are in `extractors/jvm/src/depviewer/` ([[FR-108-build-depviewer-from-a-clone-like-a-release]]). `scripts/build.sh` compiles them into the jar `build/depviewer.jar`, compiled for Java 17, which a release binary embeds ([[FR-076-build-release-binaries-for-six-platforms]]); a build without a JDK leaves it out, and then Java and Kotlin stop the scan. Later uses the Kotlin compiler for exact Kotlin ([[FR-052-analyse-kotlin-with-the-kotlin-compiler]]). Until that replaces it, the name-based Kotlin parser stays in it ([[DR-002-the-scanner-core-is-a-static-go-binary]]).

## Interfaces

- **Provides:** the extractor contract, `--describe`.
- **Needs:** [[EIF-002-jdk]], the Kotlin compiler of the project or the machine.

## Quality / Performance

The Kotlin compiler costs about 2.5 seconds for a small project and 20 seconds for OkHttp 4.12.0 (123 Kotlin files).

Java- and Kotlin-only scans produce identical JSON before and after the move ([[QR-006-internal-refactors-do-not-change-the-output]]).

## Open issues

None. The move is guarded by [[QR-006-internal-refactors-do-not-change-the-output]] ([[ISS-008-moving-java-and-kotlin-into-the-jvm-extractor-can-change-the-output]]), and the Kotlin version is read as [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] says ([[ISS-006-how-is-the-projects-kotlin-version-read-without-running-gradle]]).
