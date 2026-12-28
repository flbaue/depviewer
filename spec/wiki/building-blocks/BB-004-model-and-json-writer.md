---
id: BB-004
type: building-block
title: Model and JSON writer
status: accepted
created: 2026-11-27
updated: 2026-12-10
sources: ["[[SRC-004-guide-for-ai-coding-agents]]"]
related: ["[[ISS-191-fragment-silently-drops-nodes-with-unexpected-parents]]"]
tags: [building-block]
parent: "[[BB-011-jvm-extractor]]"
drivers: ["[[FR-001-scan-a-code-base-into-one-model]]"]
decisions: []
uses: []
location: extractors/jvm/src/depviewer/Model.java
state: current
superseded-by:
---

# Model and JSON writer

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

`Model`: the nodes, edges, packages and externals that the Java and Kotlin scanners build in [[BB-011-jvm-extractor]], which prints them as a fragment ([[CC-009-fragment-format]]). Until [[FR-075-replace-the-java-core-with-the-binary]] it was also the Java core's model and JSON writer. [[BB-016-go-scanner-core]] now writes the model of [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]].

## Interfaces

- **Provides:** add nodes and edges, `js()` escaping for [[BB-005-json-reader]].
- **Needs:** nothing.
