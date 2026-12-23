---
id: CON-003
type: constraint
title: No network access during a scan
status: review
created: 2026-11-27
updated: 2026-12-23
sources: ["[[SRC-056-chat-go-support]]", "[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-011-spec-multi-language-architecture]]", "[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]", "[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]"]
related: ["[[FR-105-run-the-projects-build-only-when-trusted]]", "[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]", "[[ISS-021-go-support-is-missing-from-the-deployment-licence-and-networ]]", "[[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]", "[[FR-147-use-the-project-s-toolchain-on-every-scan]]"]
tags: [constraint]
category: technical
---

# No network access during a scan

**Constraint.** depviewer itself downloads only the one-time installation of its extractors' pinned dependencies and a pinned toolchain fallback where one exists ([[FR-010-choose-the-toolchain-in-a-fixed-order]]). It announces these on stderr, and users can prepare both ahead of time for an offline scan.

The project's toolchain follows its own settings ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]). Go can download missing modules and switch to a downloaded toolchain, as `GOPROXY` and `GOTOOLCHAIN` say ([[FR-109-load-go-modules-as-the-user-s-environment-says]]). With `GOPROXY=off` it downloads nothing. An annotation processor of the project can use the network, as in a build.

**Rationale / origin.** The code being scanned may be confidential, and depviewer must work offline.

**Impact.** Toolchains come from the user's machine first ([[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]). [[EIF-006-package-registries]] covers the Go module proxy for both module and toolchain downloads.
