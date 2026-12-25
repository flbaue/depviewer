---
id: SRC-074
type: source
title: "Chat: Report when Kotlin is read with another version"
status: ingested
created: 2026-12-25
updated: 2026-12-25
tags: [source]
source-type: transcript
origin: "raw/ingested/2026-12-25-kotlin-version-mismatch.md"
captured: "2026-12-25"
sha256: ce4cf4bce95ead3fc3846f2337ba5cfa18d666c7456adc8f1349c3b88b3f3694
ingested-pages: ["[[FR-164-report-when-kotlin-is-read-with-another-version]]", "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[RDM-020-m13-edit-mode]]"]
---

# Chat: Report when Kotlin is read with another version

The maintainer's answers on what the reports say when Kotlin is read with another version than the project declares.

## Closing round
No question was left after the opening round.

## Decisions in the opening round
- When is it listed? → When the minor version differs, such as 2.2 and 2.4 (recommended option).
- What does `check` do? → It only lists it. The exit code never changes, also not with `--require-complete` (recommended option).
- Is it listed when `DEPVIEWER_KOTLIN` chose the compiler? → Yes (recommended option).
- Several modules that declare different versions? → One note per declared version that differs, with its modules (recommended option).
- No declared version that depviewer can read? → The reports say that it is unknown, and which compiler read the code (recommended option).
- The viewer? → Only in the tooltip of Kotlin in the header, without the incomplete mark (recommended option).
- Priority and release? → Should, in v0.7.0 (recommended option), before [[FR-150-open-a-project-in-edit-mode]].
- May the outdated sentence on the closed Issues go from [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]? → Yes. The requirement itself has not changed, so its delivery stays `implemented` (recommended option).
