---
id: CON-003
type: constraint
title: No network access during a scan
status: accepted
created: 2026-11-27
updated: 2026-12-11
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-011-spec-multi-language-architecture]]", "[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[FR-105-run-the-projects-build-only-when-trusted]]", "[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]", "[[ISS-021-go-support-is-missing-from-the-deployment-licence-and-networ]]"]
tags: [constraint]
category: technical
---

# No network access during a scan

**Constraint.** A scan does not use the network. The only exceptions are the one-time install of an extractor's pinned dependencies and a pinned toolchain download ([[FR-010-choose-the-toolchain-in-a-fixed-order]]). Both are announced on stderr and can be done ahead of time. With `--trust-project` ([[FR-105-run-the-projects-build-only-when-trusted]]), the build tools it allows may use the network too, announced on stderr; depviewer runs no build tool yet.

**Rationale / origin.** The code being scanned may be confidential, and depviewer must work offline.

**Impact.** Toolchains come from the user's machine first ([[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]). [[EIF-006-package-registries]] is the only network neighbour, until [[FR-105-run-the-projects-build-only-when-trusted]] lets build tools reach their repositories.
