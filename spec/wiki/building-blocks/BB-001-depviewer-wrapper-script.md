---
id: BB-001
type: building-block
title: depviewer wrapper script
status: review
created: 2026-11-27
updated: 2026-11-28
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-008-usage-reference]]", "[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]", "[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]"]
related: []
tags: [building-block]
parent: "[[CTX-001-depviewer-context]]"
drivers: ["[[QR-005-java-projects-scan-with-nothing-but-a-jdk]]", "[[CON-001-the-scanner-core-needs-only-a-jdk-17]]"]
decisions: []
uses: ["[[BB-002-scanner-core]]", "[[EIF-002-jdk]]", "[[BB-016-go-scanner-core]]"]
location: depviewer
state: current
superseded-by:
---

# depviewer wrapper script

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

POSIX shell script that users run. Compiles the core into `build/depviewer-classes` on first use and whenever its sources changed, passes `--template` and starts `depviewer.DepScan`. Once [[FR-075-replace-the-java-core-with-the-binary]] is delivered, it compiles `src/depviewer/` as today, builds the Go binary of [[BB-016-go-scanner-core]] with `go build` when a Go file changed, and runs it with `DEPVIEWER_HOME` set to the clone, for contributors working in a clone. Users download the binary instead.

## Interfaces

- **Provides:** `./depviewer [options] <dir>...`, later `./depviewer check …`.
- **Needs:** `javac` and `java` of a JDK 17+ ([[EIF-002-jdk]]). Once [[FR-075-replace-the-java-core-with-the-binary]] is delivered: Go and a JDK 17+.
