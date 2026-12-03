---
id: BB-016
type: building-block
title: Go scanner core
status: review
created: 2026-11-27
updated: 2026-12-02
sources: ["[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]", "[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-039-chat-grilling-the-direction-of-the-go-core-rewrite]]", "[[SRC-040-chat-decisions-on-the-fourth-review-of-the-go-core-capture]]", "[[SRC-043-chat-the-go-core-writes-the-same-data-not-the-same-bytes]]"]
related: ["[[DR-002-the-scanner-core-is-a-static-go-binary]]", "[[FR-071-ship-the-scanner-core-as-one-go-binary]]"]
tags: [building-block]
parent: "[[CTX-001-depviewer-context]]"
drivers: ["[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]", "[[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]", "[[QR-006-internal-refactors-do-not-change-the-output]]", "[[QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10]]", "[[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]]"]
decisions: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[DR-002-the-scanner-core-is-a-static-go-binary]]"]
uses: ["[[BB-009-typescript-extractor]]", "[[BB-010-dart-extractor]]", "[[BB-011-jvm-extractor]]", "[[BB-013-viewer]]", "[[EIF-001-scanned-code-base]]"]
location:
state: target
superseded-by:
---

# Go scanner core

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

The static `depviewer` binary that replaces [[BB-002-scanner-core]] and that [[BB-001-depviewer-wrapper-script]] builds and runs in a clone. Same responsibilities as the Java core: discovers modules, runs the extractors, merges their fragments into one model, resolves selectors and writes the viewer or the JSON. Contains no language analysis.

## Interfaces

- **Provides:** the same command line as [[BB-003-cli-and-orchestration]].
- **Needs:** the extractors, started as child processes. Embeds `viewer.html`, the jar of [[BB-011-jvm-extractor]], which it runs with the chosen JDK, and the TypeScript and Dart extractors ([[FR-076-build-release-binaries-for-six-platforms]]). Each resource is looked up as [[FR-072-scan-with-the-go-core]] says, and an embedded file is the last fallback.

## Quality / Performance

Produces the same data and exit codes as the Java core, without copying JDK behaviour ([[FR-071-ship-the-scanner-core-as-one-go-binary]]). Passes golangci-lint with complexity at most 10 and kills at least 80 % of mutants with its unit tests ([[QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10]], [[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]]). Delivered in the slices of [[FR-071-ship-the-scanner-core-as-one-go-binary]].
