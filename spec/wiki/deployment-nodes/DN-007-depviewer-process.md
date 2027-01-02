---
id: DN-007
type: deployment-node
title: depviewer process
status: accepted
created: 2026-11-27
updated: 2027-01-02
sources: ["[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]", "[[SRC-056-chat-go-support]]"]
related: []
tags: [deployment-node]
stereotype: container
parent: "[[DN-001-developer-machine]]"
hosts: ["[[BB-016-go-scanner-core]]", "[[BB-018-edit-server]]"]
connects:
  - {to: "[[DN-002-jvm-process]]", protocol: "child process, JSON on stdout"}
  - {to: "[[DN-003-node-js-process]]", protocol: "child process, JSON on stdout"}
  - {to: "[[DN-004-dart-process]]", protocol: "child process, JSON on stdout"}
  - {to: "[[DN-008-go-process]]", protocol: "child process, JSON on stdout"}
  - {to: "[[EIF-006-package-registries]]", protocol: HTTPS, note: "npm ci, dart pub get on first use"}
  - {to: "[[EIF-009-git]]", protocol: "child process, text on stdout", note: "changes and edit only"}
  - {to: "[[DN-005-web-browser]]", protocol: "HTTP on 127.0.0.1", note: "only depviewer edit: the app and its requests"}
technology: static Go binary
drivers: ["[[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]"]
decisions: ["[[DR-002-the-scanner-core-is-a-static-go-binary]]"]
state: current
superseded-by:
---

# depviewer process

> follows [[arc42]] (section 7)

## Purpose

The Go binary a user downloads and runs. Starts the JVM only for Java and Kotlin modules, where [[DN-002-jvm-process]] then hosts [[BB-011-jvm-extractor]] alone. `depviewer edit` keeps running as the [[BB-018-edit-server]] until the user ends it.
