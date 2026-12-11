---
id: DN-001
type: deployment-node
title: Developer machine
status: accepted
created: 2026-11-27
updated: 2026-12-11
sources: ["[[SRC-005-readme-of-depviewer]]", "[[SRC-009-supported-languages]]"]
related: ["[[ISS-021-go-support-is-missing-from-the-deployment-licence-and-networ]]"]
tags: [deployment-node]
stereotype: environment
parent:
hosts: ["[[BB-016-go-scanner-core]]"]
connects:
  - {to: "[[DN-005-web-browser]]", protocol: "file://", note: opens the written HTML}
technology: "depviewer binary with a JDK 17+, Node.js 18+ or Dart SDK 3.11+ for the scanned languages, and Go, with a JDK 17+ for Java and Kotlin, to build it from a clone"
drivers: ["[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]"]
decisions: []
state: current
superseded-by:
---

# Developer machine

> follows [[arc42]] (section 7)

## Purpose

Where users scan and check. macOS, Linux or Windows with the depviewer binary and the toolchain of each scanned language: a JDK, Node or Dart. Contributors build the binary in a clone with `scripts/build.sh`, with Go and a JDK ([[FR-108-build-depviewer-from-a-clone-like-a-release]]).
