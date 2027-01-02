---
id: SOL-003
type: solution-strategy
title: Zero setup and small enough to inspect
status: review
created: 2026-11-27
updated: 2027-01-02
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-011-spec-multi-language-architecture]]", "[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]", "[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[ISS-019-architecture-and-term-pages-still-call-delivered-work-planne]]", "[[ISS-073-three-pages-describe-an-earlier-state-of-the-viewer-and-the]]"]
tags: [solution-strategy]
drivers: ["[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]", "[[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]", "[[CON-002-the-viewer-is-one-self-contained-html-file]]", "[[CON-003-no-network-access-during-a-scan]]", "[[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]"]
decisions: ["[[DR-002-the-scanner-core-is-a-static-go-binary]]"]
state: current
superseded-by:
---

# Zero setup and small enough to inspect

> follows [[arc42]] (section 4)

## Strategy


- **Only the binary and the project's own toolchain** ([[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]], [[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]) → a static Go binary with the standard library only ([[DR-002-the-scanner-core-is-a-static-go-binary]]). In a clone, `scripts/build.sh` builds the JVM extractor jar and embeds it in `build/depviewer` ([[FR-108-build-depviewer-from-a-clone-like-a-release]]).
- **Share without a server** ([[CON-002-the-viewer-is-one-self-contained-html-file]], [[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]) → the viewer template is split into parts in `viewer/`. The scanner joins them and replaces two markers with the model and the views, so the result is one offline file. A third marker is replaced only by `depviewer edit` ([[BB-018-edit-server]]).
- **Offline and private** ([[CON-003-no-network-access-during-a-scan]]) → prepare the pinned extractor dependencies and any pinned toolchain fallback before scanning offline. On first use depviewer can fetch missing packages from [[EIF-006-package-registries]]. The project's toolchain can also access the network, as its own settings say ([[FR-147-use-the-project-s-toolchain-on-every-scan]]).
- **Small** ([[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]) → no frameworks, plain JSON output, one extractor per toolchain.
