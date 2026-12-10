---
id: BB-001
type: building-block
title: depviewer wrapper script
status: review
created: 2026-11-27
updated: 2026-12-10
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-008-usage-reference]]", "[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]", "[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-049-chat-keep-files-small-enough-for-agents]]", "[[SRC-055-chat-the-jvm-extractor-in-extractors-and-building-depviewer-yourself]]"]
related: []
tags: [building-block]
parent: "[[CTX-001-depviewer-context]]"
drivers: ["[[FR-075-replace-the-java-core-with-the-binary]]", "[[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]"]
decisions: []
uses: ["[[BB-016-go-scanner-core]]", "[[BB-011-jvm-extractor]]", "[[EIF-002-jdk]]"]
location: depviewer
state: outdated
superseded-by:
---

# depviewer wrapper script

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

POSIX shell script for contributors working in a clone ([[FR-075-replace-the-java-core-with-the-binary]]). It compiles [[BB-011-jvm-extractor]] (`src/depviewer/`) into `build/depviewer-classes` and builds the binary of [[BB-016-go-scanner-core]] into `build/depviewer-go` with `go build`, each on first use and whenever one of its sources or folders changed, and runs the binary with `DEPVIEWER_HOME` set to the clone, so it uses the working tree's classes, `viewer/` and `extractors/`. It unsets `DEPVIEWER_JVM_EXTRACTOR`, which would take the jvm extractor from elsewhere. Users download the binary instead. Deleted by [[FR-108-build-depviewer-from-a-clone-like-a-release]]: a clone builds with `scripts/build.sh`.

## Interfaces

- **Provides:** `./depviewer [options] <dir>...` and `./depviewer check …`.
- **Needs:** Go and a JDK 17+ ([[EIF-002-jdk]]).
