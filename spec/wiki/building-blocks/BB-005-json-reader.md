---
id: BB-005
type: building-block
title: JSON reader
status: accepted
created: 2026-11-27
updated: 2026-12-10
sources: ["[[SRC-004-guide-for-ai-coding-agents]]", "[[SRC-002-spec-architecture-file-and-rule-checks]]"]
related: ["[[ISS-002-does-the-json-reader-need-comment-support]]", "[[CC-002-extractor-contract]]"]
tags: [building-block]
parent: "[[BB-011-jvm-extractor]]"
drivers: []
decisions: []
uses: []
location: extractors/jvm/src/depviewer/Json.java
state: current
superseded-by:
---

# JSON reader

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

`Json`: minimal JSON reader and writer of [[BB-011-jvm-extractor]], with the standard library only: reads the request and writes the fragment ([[CC-002-extractor-contract]]). Until [[FR-075-replace-the-java-core-with-the-binary]] it also read fragments, exported views, the architecture file and baselines for the Java core. [[BB-016-go-scanner-core]] reads them with `encoding/json`.

## Interfaces

- **Provides:** parse a JSON text into maps, lists and scalars, and write them back.
- **Needs:** nothing.

## Open issues

None. Comments stay unsupported ([[ISS-002-does-the-json-reader-need-comment-support]]).
