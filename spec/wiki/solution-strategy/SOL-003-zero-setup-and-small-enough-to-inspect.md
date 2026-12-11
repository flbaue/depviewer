---
id: SOL-003
type: solution-strategy
title: Zero setup and small enough to inspect
status: accepted
created: 2026-11-27
updated: 2026-12-11
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-011-spec-multi-language-architecture]]", "[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]", "[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[ISS-019-architecture-and-term-pages-still-call-delivered-work-planne]]"]
tags: [solution-strategy]
drivers: ["[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]", "[[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]", "[[CON-002-the-viewer-is-one-self-contained-html-file]]", "[[CON-003-no-network-access-during-a-scan]]", "[[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]"]
decisions: ["[[DR-002-the-scanner-core-is-a-static-go-binary]]"]
state: current
superseded-by:
---

# Zero setup and small enough to inspect

> follows [[arc42]] (section 4)

## Strategy


- **Only the binary and the project's own toolchain** ([[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]], [[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]) → a static Go binary with the standard library only ([[DR-002-the-scanner-core-is-a-static-go-binary]]). In a clone, [[BB-001-depviewer-wrapper-script]] compiles the jvm extractor with javac and builds the binary with `go build` whenever the sources change ([[FR-075-replace-the-java-core-with-the-binary]]).
- **Share without a server** ([[CON-002-the-viewer-is-one-self-contained-html-file]], [[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]) → the viewer template is five parts in `viewer/`. The scanner joins them and replaces two markers with the model and the views, so the result is one offline file.
- **Offline and private** ([[CON-003-no-network-access-during-a-scan]]) → no network during a scan, unless `--trust-project` lets build tools run, once [[FR-105-run-the-projects-build-only-when-trusted]] is built. Only the extractors' pinned dependencies are installed once from [[EIF-006-package-registries]].
- **Small** ([[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]) → no frameworks, plain JSON output, one extractor per toolchain.
