---
id: EIF-006
type: external-interface
title: Package registries
status: accepted
created: 2026-11-27
updated: 2026-12-11
sources: ["[[SRC-011-spec-multi-language-architecture]]", "[[SRC-009-supported-languages]]", "[[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]"]
related: ["[[CTX-001-depviewer-context]]", "[[FR-105-run-the-projects-build-only-when-trusted]]", "[[ISS-021-go-support-is-missing-from-the-deployment-licence-and-networ]]"]
tags: [external-interface]
partner: npm registry and pub.dev
tier:
short-title: npm / pub.dev
flows:
  - {data: extractor dependencies, direction: inbound, format: "npm ci, dart pub get", trigger: first use of an extractor, label: packages}
---

# Package registries

**Purpose.** Deliver the pinned dependencies of the TypeScript and Dart extractors.

**Flows.** On first use the core runs `npm ci` in `extractors/typescript/` or `dart pub get` in
`extractors/dart/`, announced on stderr. This can be done ahead of time for offline use. Until [[FR-105-run-the-projects-build-only-when-trusted]], it is the
only network access of a scan ([[CON-003-no-network-access-during-a-scan]]).

**Belongs to.** [[CTX-001-depviewer-context]]
