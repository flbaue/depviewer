---
id: FR-010
type: functional-requirement
title: Choose the toolchain in a fixed order
status: review
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-028-github-issue-12-toolchain-selection-user-s-first-pinned-fallback-and-analysis-prov]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-040-chat-decisions-on-the-fourth-review-of-the-go-core-capture]]", "[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]", "[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]"]
related: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[ISS-006-how-is-the-projects-kotlin-version-read-without-running-gradle]]", "[[ISS-009-results-can-differ-between-machines]]", "[[FR-105-run-the-projects-build-only-when-trusted]]", "[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]", "[[CC-002-extractor-contract]]", "[[SOL-002-each-language-is-analysed-by-its-own-toolchain]]", "[[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]", "[[FR-147-use-the-project-s-toolchain-on-every-scan]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-009-typescript-extractor]]", "[[BB-010-dart-extractor]]", "[[BB-011-jvm-extractor]]"]
priority: Must
lane: backbone
order: 9
goal: []
delivery: implemented
delivery-checked: "2026-12-24T20:45:00+00:00"
---

# Choose the toolchain in a fixed order

## Rationale

The same toolchain versions as the user's build understand the same syntax and settings, and a pinned fallback keeps zero setup ([[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]).

## Requirement

For each extractor the toolchain is chosen in this order: an override `DEPVIEWER_<TOOL>`, the project's own version, the tool on the `PATH`, a pinned download where one exists, else the language is skipped ([[FR-007-skip-a-language-whose-toolchain-is-missing]]; Java and Kotlin stop the scan instead when there is no JDK, and Kotlin code is skipped when there is no supported Kotlin compiler, [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]). For Java and Kotlin the last candidates are the `java` on the `PATH` and then `$JAVA_HOME/bin/java`, both recorded as `source: path` ([[FR-072-scan-with-the-go-core]]). A candidate is used only if its version is in the extractor's supported range, which the extractor checks with `--describe`. Two machines can therefore pick different versions. Provenance ([[FR-011-record-the-provenance-of-every-language-and-module]]) shows it, and `DEPVIEWER_<TOOL>` pins one version in CI ([[ISS-009-results-can-differ-between-machines]]).

## Acceptance criteria

- [x] With a supported `typescript` in the project's `node_modules`, the scan uses it and records `source: project`.
- [x] An unsupported version is reported and the next candidate is tried.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
