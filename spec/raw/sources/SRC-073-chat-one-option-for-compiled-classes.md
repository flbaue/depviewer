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
sha256: 884e920c44e85abefb22b87865e06329abe33b98bee40a59bcbaaed3e2f3c666
ingested-pages: ["[[FR-163-make-classes-enough-for-java-next-to-kotlin]]", "[[FR-070-read-dependencies-from-compiled-classes]]", "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[RDM-020-m13-edit-mode]]"]
---

# Chat: One option for compiled classes

The maintainer's decision that `--classes` alone is enough for a built project, with a note when it is missing and the same option for the MCP tools.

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
