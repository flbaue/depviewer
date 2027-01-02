---
id: DN-001
type: deployment-node
title: Developer machine
status: accepted
created: 2026-11-27
updated: 2027-01-02
sources: ["[[SRC-056-chat-go-support]]", "[[SRC-005-readme-of-depviewer]]", "[[SRC-009-supported-languages]]"]
related: ["[[ISS-021-go-support-is-missing-from-the-deployment-licence-and-networ]]"]
tags: [deployment-node]
stereotype: environment
parent:
hosts: ["[[BB-016-go-scanner-core]]"]
connects:
  - {to: "[[DN-005-web-browser]]", protocol: "file://", note: opens the written HTML}
technology: "depviewer binary with a JDK 17+, Node.js 18+, Dart SDK 3.11+ or Go 1.26+ for the scanned languages, and for Kotlin also a Kotlin compiler 2.2 to 2.5. Git is optional"
drivers: ["[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]"]
decisions: []
state: current
superseded-by:
---

# Developer machine

> follows [[arc42]] (section 7)

## Purpose

Where users scan and check. macOS, Linux or Windows with the depviewer binary and the toolchain of each scanned language: a JDK, Node, Dart or Go, and for Kotlin the Kotlin compiler of the project's build. Contributors build the binary in a clone with `scripts/build.sh`, with Go, a JDK and, the first time, the network for three Kotlin compilers ([[FR-108-build-depviewer-from-a-clone-like-a-release]]).

While `depviewer edit` runs, [[DN-007-depviewer-process]] also listens on `127.0.0.1`, for the browser of this machine only ([[QR-015-edit-mode-answers-only-its-own-browser-tab]]).
