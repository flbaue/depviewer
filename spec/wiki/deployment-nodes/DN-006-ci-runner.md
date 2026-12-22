---
id: DN-006
type: deployment-node
title: CI runner
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-056-chat-go-support]]", "[[SRC-004-guide-for-ai-coding-agents]]"]
related: ["[[ISS-021-go-support-is-missing-from-the-deployment-licence-and-networ]]"]
tags: [deployment-node]
stereotype: environment
parent:
hosts: ["[[BB-016-go-scanner-core]]", "[[BB-009-typescript-extractor]]", "[[BB-010-dart-extractor]]", "[[BB-011-jvm-extractor]]", "[[BB-017-go-extractor]]"]
connects:
  - {to: "[[EIF-005-ci-pipeline]]", protocol: "exit code, reports"}
technology: "depviewer's own CI: GitHub Actions ubuntu-latest with Go, Temurin 17 (and 25 to compile the jvm extractor), Node 22, Dart 3.12.0 and Chrome, windows-latest for the release binary, and the GitHub Action on ubuntu-latest, macos-latest and windows-latest"
drivers: []
decisions: []
state: current
superseded-by:
---

# CI runner

> follows [[arc42]] (section 7)

## Purpose

Runs `scripts/check.sh` for depviewer itself, and `depviewer check` for teams that use it. The `go-versions` job checks the Go extractor with Go 1.26.0 and the latest stable Go release.
