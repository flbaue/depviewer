---
id: QR-011
type: quality-requirement
title: The Go core passes golangci-lint with complexity at most 10
status: review
created: 2026-11-28
updated: 2026-11-29
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-040-chat-decisions-on-the-fourth-review-of-the-go-core-capture]]", "[[SRC-042-chat-decisions-while-building-the-first-slice-of-the-go-core]]"]
related: ["[[QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants]]"]
tags: [quality-requirement]
dimensions: [maintainable]
priority: should
testable: true
---

# The Go core passes golangci-lint with complexity at most 10

**Q42 dimensions.** Maintainable.

No function of the Go core is too branchy to read, test and change safely.

**Scenario (Q42 quality scenario).**  <!-- follows [[Q42]], https://quality.arc42.org -->
- **Source.** A [[STK-005-contributors|contributor]] or an [[STK-003-ai-coding-agents|AI coding agent]].
- **Stimulus.** Changes Go code of [[BB-016-go-scanner-core]] and runs `scripts/check.sh`, or opens a PR.
- **Environment.** Locally with golangci-lint installed, or in CI.
- **Response.** golangci-lint v2, at an exact version pinned in the CI workflow and `scripts/check.sh` and never in the core's `go.mod`, runs its default linters (`govet`, `staticcheck`, `errcheck`, `ineffassign`, `unused`) and `gocyclo`, and fails the check on any finding.
- **Measure.** Zero findings. No function has a cyclomatic complexity above 10 as `gocyclo` counts it (`min-complexity: 10`). No `//nolint` for `gocyclo`. golangci-lint is built from source with `go install`, because its release binaries are built with an older Go than [[CON-013-the-scanner-core-is-go-with-the-standard-library-only]] names. `check.sh` skips the linter with a note when the pinned version is not installed or was built with an older Go minor version than the build's. CI never skips it.

**Applies to.** [[FR-071-ship-the-scanner-core-as-one-go-binary]], from the first commit of Go code, the whole module without build tags. Only the embed declaration of [[FR-076-build-release-binaries-for-six-platforms]] is behind a tag.
**Tensions.** golangci-lint is third-party tooling ([[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]). It is a development tool and never part of the binary, so [[CON-013-the-scanner-core-is-go-with-the-standard-library-only]] holds. The jvm extractor, the TypeScript and Dart extractors and the viewer are not covered yet.
