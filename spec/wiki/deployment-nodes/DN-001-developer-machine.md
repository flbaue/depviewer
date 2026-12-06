---
id: DN-001
type: deployment-node
title: Developer machine
status: accepted
created: 2026-11-27
updated: 2026-12-06
sources: ["[[SRC-005-readme-of-depviewer]]", "[[SRC-009-supported-languages]]"]
related: []
tags: [deployment-node]
stereotype: environment
parent:
hosts: ["[[BB-016-go-scanner-core]]", "[[BB-001-depviewer-wrapper-script]]"]
connects:
  - {to: "[[DN-005-web-browser]]", protocol: "file://", note: opens the written HTML}
technology: "depviewer binary with a JDK 17+, Node.js 18+ or Dart SDK 3.11+ for the scanned languages, and Go and a JDK 17+ in a clone"
drivers: ["[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]"]
decisions: []
state: current
superseded-by:
---

# Developer machine

> follows [[arc42]] (section 7)

## Purpose

Where users scan and check. macOS, Linux or Windows with the depviewer binary and the toolchain of each scanned language: a JDK, Node or Dart. Contributors run [[BB-001-depviewer-wrapper-script]] in a clone, with Go and a JDK ([[FR-075-replace-the-java-core-with-the-binary]]).
