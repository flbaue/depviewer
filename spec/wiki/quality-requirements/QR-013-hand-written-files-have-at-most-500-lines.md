---
id: QR-013
type: quality-requirement
title: Hand-written files have at most 500 lines
status: draft
created: 2026-12-06
updated: 2026-12-06
sources: ["[[SRC-049-chat-keep-files-small-enough-for-agents]]"]
related: ["[[QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10]]", "[[CON-002-the-viewer-is-one-self-contained-html-file]]"]
tags: [quality-requirement]
dimensions: [maintainable]
priority: should
testable: true
---

# Hand-written files have at most 500 lines

**Q42 dimensions.** Maintainable.

An [[STK-003-ai-coding-agents|AI coding agent]] or a [[STK-005-contributors|contributor]] can read any file of depviewer whole, in one go.

**Scenario (Q42 quality scenario).**  <!-- follows [[Q42]], https://quality.arc42.org -->
- **Source.** An AI coding agent or a contributor.
- **Stimulus.** Adds or changes a tracked file and runs `scripts/check.sh`, or opens a PR.
- **Environment.** Locally or in CI.
- **Response.** `check.sh` counts the lines of every tracked text file in scope and fails on a file above the limit, naming the file and its count.
- **Measure.** Every file in scope has at most 500 lines. A file on the list of oversized files must not grow beyond its recorded count and leaves the list once it has at most 500 lines. The requirement is met when that list is empty.

**Scope.** Every tracked text file written and maintained by hand: code, tests, scripts, docs, the wiki and the viewer's source. Out of scope, as one list in the check: `LICENSE`, lockfiles, `test/fixture*/`, `spec/raw/`, files taken over from systems42 in `spec/_system/`, and `spec/_system/log.md` and `spec/_system/index.md`, whose paths and format belong to systems42.

**Oversized files on 2026-12-06.** `viewer.html` (1241), `internal/arch/rules.go` (1114), `src/depviewer/KotlinScanner.java` (1086), `scripts/check.sh` (1064), `internal/toolchain/toolchain_test.go` (862), `internal/cli/check.go` (575), `internal/toolchain/toolchain.go` (566), `internal/query/query_test.go` (536), `internal/cli/cli_test.go` (514), `internal/bundle/bundle_test.go` (503). Planned for the milestone `m3-agent-interface`. The check with this list comes first. Each split is its own PR and keeps the output unchanged ([[QR-006-internal-refactors-do-not-change-the-output]]).

**Applies to.** The whole repository. The viewer's source is split into parts that the core assembles into one HTML file ([[CON-002-the-viewer-is-one-self-contained-html-file]], [[BB-013-viewer]]). `--template <file>` keeps taking one finished HTML file. Without it, the core assembles the parts from `DEPVIEWER_HOME` or from the files a release build embeds.
**Tensions.** [[CON-002-the-viewer-is-one-self-contained-html-file]] holds for the viewer the core writes, not for its source. [[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]: the core assembles the viewer, so no build tool is added.
