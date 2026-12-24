---
id: SRC-073
type: source
title: "Chat: One option for compiled classes"
status: ingested
created: 2026-12-24
updated: 2026-12-24
tags: [source]
source-type: transcript
origin: "raw/ingested/2026-12-24-one-option-for-compiled-classes.md"
captured: "2026-12-24"
sha256: d10fd34b7c0ac353924331681509a53fd200a174e9939edc98d0b938739c884d
ingested-pages: ["[[FR-163-read-compiled-classes-over-mcp]]", "[[FR-070-read-dependencies-from-compiled-classes]]", "[[RDM-020-m13-edit-mode]]"]
---

# Chat: One option for compiled classes

The maintainer's decision to give the MCP tools the option `--classes`. A larger plan for this option was dropped on the same day.

## Closing round
1. Where in m13? → Next, before [[FR-150-open-a-project-in-edit-mode]] (recommended option).
2. When does the note about a missing `--classes` appear? → Only when the project's own classes on the classpath come from Kotlin files (recommended option).
3. Do the same rules hold for class folders that come through `--cp` or `target/classpath.txt`? → Yes. With `--classes`, old classes are left out there too. Without it, the note appears (recommended option).
4. What about a compiled class whose source file was deleted or renamed? → With `--classes` it is left out too (recommended option).
5. Do annotation processors run from a class folder that `--classes` adds? → No. A folder named with `--cp` or in `target/classpath.txt` works as today (recommended option).
6. Does answer 4 also hold for generated code, whose source lies in a folder that is not scanned? → No. A class is left out only when no source file for it exists in the project, also not in generated folders or excluded code (recommended option).

## Decisions in the opening round
- What to capture? → One requirement with all three points: `--classes` alone is enough, a note when it is missing, and a `classes` option for the MCP tools (recommended option).
- Which release? → v0.7.0 (recommended option).
- What does `javac` get for a source file that changed after the build? → Classes older than their source are left out, and the scan advises to build again (recommended option).
- How does depviewer say that `--classes` is missing? → A note in the terminal and a known limit in the reports. It never fails a check (recommended option).

## Decision after the closing round
- Does [[FR-163-read-compiled-classes-over-mcp]] still cover more than the MCP tools? → No, it shrinks to the `classes` option. [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] solves the rest without a build. This replaces answers 2 to 6 of the closing round and the decisions of the opening round, except the release.
- Which of the two is built first? → [[FR-163-read-compiled-classes-over-mcp]], because it is small and agents need it until [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] is delivered (recommended option).
