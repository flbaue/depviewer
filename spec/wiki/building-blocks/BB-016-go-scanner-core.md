---
id: BB-016
type: building-block
title: Go scanner core
status: review
created: 2026-11-27
updated: 2027-01-02
sources: ["[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]", "[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-039-chat-grilling-the-direction-of-the-go-core-rewrite]]", "[[SRC-040-chat-decisions-on-the-fourth-review-of-the-go-core-capture]]", "[[SRC-043-chat-the-go-core-writes-the-same-data-not-the-same-bytes]]", "[[SRC-049-chat-keep-files-small-enough-for-agents]]", "[[SRC-056-chat-go-support]]"]
related: ["[[DR-002-the-scanner-core-is-a-static-go-binary]]", "[[FR-071-ship-the-scanner-core-as-one-go-binary]]", "[[ISS-064-the-order-of-folders-on-disk-decides-the-order-of-the-model]]", "[[ISS-067-the-core-reads-back-the-model-it-wrote-as-untyped-json]]", "[[ISS-068-adding-a-language-changes-many-places-in-the-core]]", "[[ISS-110-valid-module-lines-in-go-mod-are-misread]]", "[[ISS-114-one-unreadable-folder-may-fail-the-scan-of-every-language]]", "[[ISS-130-a-scan-reads-vendored-tools-and-built-javascript]]", "[[ISS-145-a-byte-order-mark-hides-the-name-in-package-json]]", "[[ISS-162-dart-packages-inside-test-lose-the-test-flag]]", "[[ISS-174-packages-named-like-build-output-are-left-out]]", "[[ISS-201-mcp-tool-argument-type-assertion-could-panic]]", "[[ISS-202-jsonv-rawmessage-bypasses-html-escaping]]", "[[ISS-203-bundle-lock-ignores-chtimes-errors]]", "[[ISS-208-mcp-option-values-may-start-with-dash]]", "[[ISS-210-action-annotate-output-runs-outside-stop-commands]]", "[[ISS-212-example-hook-script-processes-untrusted-output-with-awk]]", "[[ISS-213-check-workflow-executes-pr-controlled-code]]", "[[ISS-214-homebrew-tap-token-compromise-supply-chain]]", "[[ISS-215-release-build-downloads-kotlin-compilers-supply-chain]]", "[[ISS-224-the-architecture-pages-do-not-know-that-depviewer-runs-git]]", "[[ISS-225-building-blocks-miss-the-rescan-and-the-review-of-changes]]"]
tags: [building-block]
parent: "[[CTX-001-depviewer-context]]"
drivers: ["[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]", "[[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]", "[[QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10]]", "[[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]]", "[[FR-002-find-modules-by-their-build-markers]]", "[[FR-007-skip-a-language-whose-toolchain-is-missing]]", "[[FR-010-choose-the-toolchain-in-a-fixed-order]]", "[[FR-012-link-the-modules-of-a-monorepo]]", "[[FR-025-declare-the-architecture-in-a-file]]", "[[FR-029-check-the-code-against-architecture-rules]]", "[[FR-035-run-the-check-from-the-command-line-and-in-ci]]", "[[FR-036-provide-the-check-command-and-its-exit-codes]]", "[[FR-040-show-rule-violations-in-the-viewer]]", "[[CON-005-selectors-are-resolved-only-in-the-scanner-core]]", "[[QR-003-the-check-takes-about-as-long-as-a-scan]]", "[[FR-080-mark-the-new-dependencies-of-a-grown-cycle]]", "[[FR-082-describe-the-architecture-in-a-few-lines]]", "[[FR-049-report-violations-as-sarif]]", "[[FR-050-check-only-the-files-a-change-touches]]", "[[FR-069-give-native-platform-modules-of-flutter-apps-useful-names]]", "[[FR-070-read-dependencies-from-compiled-classes]]", "[[FR-147-use-the-project-s-toolchain-on-every-scan]]", "[[FR-053-analyse-go]]", "[[FR-110-find-go-modules-packages-and-files]]"]
decisions: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[DR-002-the-scanner-core-is-a-static-go-binary]]"]
uses: ["[[BB-009-typescript-extractor]]", "[[BB-010-dart-extractor]]", "[[BB-011-jvm-extractor]]", "[[BB-017-go-extractor]]", "[[BB-013-viewer]]", "[[BB-014-query-commands]]", "[[EIF-001-scanned-code-base]]", "[[EIF-009-git]]"]
location: cmd/depviewer/, internal/, schema/
state: current
superseded-by:
---

# Go scanner core

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

The static `depviewer` binary that replaced [[BB-002-scanner-core]] ([[FR-075-replace-the-java-core-with-the-binary]]) and that `scripts/build.sh` builds in a clone ([[FR-108-build-depviewer-from-a-clone-like-a-release]]). It discovers modules, runs the extractors, merges their fragments into one model, resolves selectors and writes the viewer or the JSON. Contains no language analysis.

## Interfaces

- **Provides:** the command line of [[FR-009-write-the-viewer-or-the-model]] with [[FR-157-show-the-architecture-on-every-scan]], [[FR-036-provide-the-check-command-and-its-exit-codes]] with [[FR-080-mark-the-new-dependencies-of-a-grown-cycle]], [[FR-049-report-violations-as-sarif]] and [[FR-050-check-only-the-files-a-change-touches]], [[FR-045-query-dependents-dependencies-paths-and-cycles]] (through [[BB-014-query-commands]]), [[FR-082-describe-the-architecture-in-a-few-lines]], `depviewer changes` ([[FR-158-review-changes-to-the-architecture-one-by-one]]), [[FR-085-propose-a-draft-architecture-file]], [[FR-150-open-a-project-in-edit-mode]] (through [[BB-018-edit-server]]) and [[FR-047-serve-scan-query-and-check-over-mcp]] (through [[BB-015-mcp-server]]). The files in `schema/` describe the architecture file and the JSON reports ([[FR-086-validate-the-architecture-file-with-a-json-schema]]).
- **Needs:** the extractors, started as child processes. For `changes` and `edit` also [[EIF-009-git]], if it is installed, to read the architecture file of a commit. Embeds `viewer/`, the jar of [[BB-011-jvm-extractor]], which it runs with the chosen JDK, and the TypeScript, Dart and Go extractors ([[FR-076-build-release-binaries-for-six-platforms]]). Each resource is looked up as [[FR-072-scan-with-the-go-core]] says, and an embedded file is the last fallback. The Go extractor ([[BB-017-go-extractor]]) is compiled with the chosen `go` into the user cache before its first run ([[FR-053-analyse-go]]).

## Quality / Performance

Produced the same data and exit codes as the Java core until it replaced it, without copying JDK behaviour ([[FR-071-ship-the-scanner-core-as-one-go-binary]]). Passes golangci-lint with complexity at most 10 and kills at least 80 % of mutants with its unit tests ([[QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10]], [[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]]). Keeps the model JSON compact: real projects have hundreds of thousands of edges, and optional fields are omitted when empty. Delivered in the slices of [[FR-071-ship-the-scanner-core-as-one-go-binary]].
