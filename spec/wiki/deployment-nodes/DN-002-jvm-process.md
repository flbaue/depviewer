---
id: DN-002
type: deployment-node
title: JVM process
status: accepted
created: 2026-11-27
updated: 2026-12-06
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]"]
related: []
tags: [deployment-node]
stereotype: container
parent: "[[DN-001-developer-machine]]"
hosts: ["[[BB-011-jvm-extractor]]"]
connects:
  - {to: "[[DN-003-node-js-process]]", protocol: "child process, JSON on stdout"}
  - {to: "[[DN-004-dart-process]]", protocol: "child process, JSON on stdout"}
  - {to: "[[EIF-006-package-registries]]", protocol: HTTPS, note: "npm ci, dart pub get on first use"}
technology: JDK 17+
drivers: ["[[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]"]
decisions: ["[[DR-002-the-scanner-core-is-a-static-go-binary]]"]
state: current
superseded-by:
---

# JVM process

> follows [[arc42]] (section 7)

## Purpose

Runs only the [[BB-011-jvm-extractor]], started by [[DN-007-depviewer-process]] for Java and Kotlin modules. Until [[FR-075-replace-the-java-core-with-the-binary]] it also ran the Java scanner core.
