---
id: EIF-002
type: external-interface
title: JDK
status: accepted
created: 2026-11-27
updated: 2026-12-10
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-009-supported-languages]]", "[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]"]
related: ["[[CTX-001-depviewer-context]]"]
tags: [external-interface]
partner: "JDK 17 or newer with javac (Trees API)"
tier:
short-title: JDK
flows:
  - {data: Java sources and classpath, direction: outbound, format: "javac API, in process", trigger: scan of a Java module, label: compile}
  - {data: attributed syntax trees, direction: inbound, format: "javac API, in process", label: trees}
---

# JDK

**Purpose.** Runs the [[BB-011-jvm-extractor]] and resolves Java references exactly with javac's Trees API.

**Flows.** The jvm extractor passes Java sources and the classpath to javac inside its own process
and reads the parsed and attributed syntax trees back. Only Java and Kotlin projects need a JDK
([[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]), and a build of the binary with the jvm extractor ([[FR-108-build-depviewer-from-a-clone-like-a-release]]).

**Belongs to.** [[CTX-001-depviewer-context]]
