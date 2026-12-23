---
id: CON-003
type: constraint
title: No network access during a scan
status: accepted
created: 2026-11-27
updated: 2026-12-23
sources: ["[[SRC-056-chat-go-support]]", "[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-011-spec-multi-language-architecture]]", "[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[FR-105-run-the-projects-build-only-when-trusted]]", "[[CON-014-a-scan-runs-no-code-of-the-scanned-project]]", "[[ISS-021-go-support-is-missing-from-the-deployment-licence-and-networ]]", "[[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]", "[[FR-147-use-the-project-s-toolchain-on-every-scan]]"]
tags: [constraint]
category: technical
---

# No network access during a scan

**Constraint.** By default, the only permitted downloads are the one-time installation of pinned extractor dependencies and a pinned toolchain fallback where available ([[FR-010-choose-the-toolchain-in-a-fixed-order]]). depviewer announces these on stderr. Users can prepare both ahead of time for an offline scan.

With `--trust-project` ([[FR-105-run-the-projects-build-only-when-trusted]]), depviewer warns on stderr that project tools may also use the network. Go can download project modules and switch to a downloaded toolchain according to the user's environment ([[FR-109-load-go-modules-without-running-the-projects-code]]).

**Rationale / origin.** The code being scanned may be confidential, and depviewer must work offline.

**Impact.** Toolchains come from the user's machine first ([[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]). [[EIF-006-package-registries]] covers the Go module proxy for both module and toolchain downloads. Without trust, the Go extractor sets `GOPROXY=off` and `GOTOOLCHAIN=local`.
