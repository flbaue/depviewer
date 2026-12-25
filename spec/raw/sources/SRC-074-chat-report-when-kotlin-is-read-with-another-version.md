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
sha256: 8f3cd870157c9a926dee2cc9b2fdd677301a283afdad6ea80f452307cfbce359
ingested-pages: ["[[FR-164-report-when-kotlin-is-read-with-another-version]]", "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[RDM-020-m13-edit-mode]]"]
---

# Chat: Report when Kotlin is read with another version

The maintainer's answers on what the reports say when Kotlin is read with another version than the project declares.

## Closing round
1. What does the entry advise? → What fits the case: an override, different versions in one project, an unknown version, or a missing build (recommended option).
2. Which version counts when a module finds several? → The nearest one to its folder (recommended option).
3. What does `check --model` say for a model of v0.6 or earlier? → Nothing in the text report, `null` in the JSON (recommended option).
4. Are the entry in the scan's output, in the JSON of `query`, over MCP and in the model, none for skipped Kotlin code, and "unknown" for a folder without any build file wanted? → Yes, all (recommended option).
5. The scan takes the newest of all declarations up to the root. How does that fit answer 2? → The scan uses the nearest declaration of each module too, and the newest supported one among the modules reads the code (recommended option).

## Decisions in the opening round
- When is it listed? → When the minor version differs, such as 2.2 and 2.4 (recommended option).
- What does `check` do? → It only lists it. The exit code never changes, also not with `--require-complete` (recommended option).
- Is it listed when `DEPVIEWER_KOTLIN` chose the compiler? → Yes (recommended option).
- Several modules that declare different versions? → One note per declared version that differs, with its modules (recommended option).
- No declared version that depviewer can read? → The reports say that it is unknown, and which compiler read the code (recommended option).
- The viewer? → Only in the tooltip of Kotlin in the header, without the incomplete mark (recommended option).
- Priority and release? → Should, in v0.7.0 (recommended option), before [[FR-150-open-a-project-in-edit-mode]].
- May the outdated sentence on the closed Issues go from [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]? → Yes. The requirement itself has not changed, so its delivery stays `implemented` (recommended option).
