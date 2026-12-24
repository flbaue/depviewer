---
id: ISS-077
type: issue
title: One unreadable Kotlin file stops the whole scan
status: resolved
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-008-kotlin-scanner]]", "[[FR-004-analyse-kotlin-by-name]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-24
---

# One unreadable Kotlin file stops the whole scan

**What's unresolved.** How should the Kotlin scanner treat a file it cannot read or parse?

**Affects.** [[BB-008-kotlin-scanner]], [[CC-002-extractor-contract]], [[FR-004-analyse-kotlin-by-name]], [[FR-119-count-errors-per-language-and-mark-incomplete-languages]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21, the main case twice. A `.kt` file with one Latin-1 byte in a comment ends the scan with `MalformedInputException` and exit code 1. No model is written for any language, and the trace does not name the file. The same happens with:
- a dangling symlink, such as the lock file `.#J.kt` of Emacs (`NoSuchFileException`)
- a file that ends after `constructor() :` (`extractors/jvm/src/depviewer/KotlinDeclarations.java:362`)
- an empty backtick name (`extractors/jvm/src/depviewer/KotlinScanner.java:381`)
- a file named `.kt` (`extractors/jvm/src/depviewer/KotlinDeclarations.java:38`)

`extractors/jvm/src/depviewer/KotlinDeclarations.java:28` reads the file and nothing catches the exception. Java counts an error for such a file and scans the rest. `extractors/AGENTS.md` says that one bad file never stops an extractor.

**Options.**
1. Catch errors per file while reading, declaring and resolving. Decode invalid bytes as replacement characters, name the file and count a Kotlin error. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Option 1, decided by the maintainer on 2026-12-24. The scanner names the file and counts one Kotlin error when a file has bytes that are not UTF-8, cannot be read or makes the parser give up. The other files are scanned as before. The last three cases above are read without an error, because the parser now takes what such a file holds. The behaviour is in [[FR-004-analyse-kotlin-by-name]], the check in `kotlin_bad_file` of `scripts/check/kotlin.sh`.
