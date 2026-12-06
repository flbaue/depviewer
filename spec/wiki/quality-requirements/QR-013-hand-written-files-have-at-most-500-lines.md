---
id: QR-013
type: quality-requirement
title: Hand-written files have at most 500 lines
status: accepted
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

Files written by hand stay small enough for an [[STK-003-ai-coding-agents|AI coding agent]] and a [[STK-005-contributors|contributor]] to work with.

**Scenario (Q42 quality scenario).**  <!-- follows [[Q42]], https://quality.arc42.org -->
- **Source.** An AI coding agent or a contributor.
- **Stimulus.** Adds or changes a tracked file and runs `scripts/check.sh`, or opens a PR.
- **Environment.** Locally or in CI.
- **Response.** `check.sh` counts the lines of every tracked text file in scope. It fails on a file with more than 500 lines, unless the file is on the list of oversized files and has not grown beyond its recorded count.
- **Measure.** No file in scope has more than 500 lines and the list is empty. Until then, no listed file grows and no other file has more than 500 lines. A file leaves the list once it has at most 500 lines. On 2026-12-06 the list holds `viewer.html` (1241), `internal/arch/rules.go` (1114), `src/depviewer/KotlinScanner.java` (1086), `scripts/check.sh` (1064), `internal/toolchain/toolchain_test.go` (862), `internal/cli/check.go` (575), `internal/toolchain/toolchain.go` (566), `internal/query/query_test.go` (536), `internal/cli/cli_test.go` (514) and `internal/bundle/bundle_test.go` (503).

**Applies to.** Every tracked text file written and maintained by hand: code, tests, scripts, docs, the wiki and the viewer's source. Out of scope, as one list in the check: `LICENSE`, lockfiles, `test/fixture*/`, `spec/raw/`, files taken over from elsewhere (such as the systems42 parts of the wiki), and `spec/_system/log.md` and `spec/_system/index.md`, whose paths and format belong to systems42. Planned for the milestone `m3-agent-interface`: the check with the list first, then each split in its own PR. The viewer's source is split into parts that the core assembles into the one HTML file. `--template <file>` keeps taking one finished HTML file. Without it, the core assembles the parts from `DEPVIEWER_HOME` or from the files a release build embeds. This changes how [[FR-072-scan-with-the-go-core]], [[FR-076-build-release-binaries-for-six-platforms]], [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]], [[FR-020-open-a-model-in-the-viewer]], [[BB-016-go-scanner-core]] and [[DR-002-the-scanner-core-is-a-static-go-binary]] name `viewer.html`.
**Tensions.** [[CON-002-the-viewer-is-one-self-contained-html-file]] holds for the viewer the core writes. [[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]: no build tool is added.
