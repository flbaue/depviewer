---
id: EIF-006
type: external-interface
title: Package registries
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-056-chat-go-support]]", "[[SRC-011-spec-multi-language-architecture]]", "[[SRC-009-supported-languages]]", "[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[CTX-001-depviewer-context]]", "[[FR-105-run-the-projects-build-only-when-trusted]]", "[[ISS-021-go-support-is-missing-from-the-deployment-licence-and-networ]]"]
tags: [external-interface]
partner: npm registry, pub.dev and Go module proxy
tier:
short-title: Package registries
flows:
  - {data: extractor dependencies, direction: inbound, format: "npm ci, dart pub get", trigger: first use of an extractor, label: packages}
  - {data: Go modules, direction: inbound, format: module zip, trigger: trusted scan needs a missing module, label: modules}
  - {data: Go toolchain, direction: inbound, format: module zip, trigger: trusted scan needs a different Go version, label: toolchain}
---

# Package registries

**Purpose.** Deliver the pinned dependencies of the TypeScript and Dart extractors. Supply missing modules and toolchains to Go during trusted scans.

**Flows.** On first use the core runs `npm ci` in `extractors/typescript/` or `dart pub get` in
`extractors/dart/`, announced on stderr. This can be done ahead of time for offline use. The Go extractor ships with its dependencies. With `--trust-project` ([[FR-105-run-the-projects-build-only-when-trusted]]), Go can use the configured proxy to download modules and toolchains as the project requires ([[CON-003-no-network-access-during-a-scan]]).

**Belongs to.** [[CTX-001-depviewer-context]]
