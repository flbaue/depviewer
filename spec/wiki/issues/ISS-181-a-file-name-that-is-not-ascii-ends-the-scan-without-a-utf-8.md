---
id: ISS-181
type: issue
title: A file name that is not ASCII ends the scan without a UTF-8 locale
status: open
created: 2026-12-24
updated: 2026-12-28
sources: []
related: ["[[ISS-200-six-issue-pages-have-no-inbound-links]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A file name that is not ASCII ends the scan without a UTF-8 locale

**What's unresolved.** What should the `jvm` extractor do with a file name that Java cannot represent in the current locale?

**Affects.** [[BB-011-jvm-extractor]], [[CC-002-extractor-contract]], [[FR-003-analyse-java-with-the-jdk-compiler]], [[FR-004-analyse-kotlin-by-name]].

**Context / evidence.** Tested on 2026-12-24 at commit `643c797` with JDK 21 on Linux. With `LC_ALL=C`, a project with the file `Café.java` ends the scan with `InvalidPathException` and no model is written for any language. The same happens with a `.kt` file. With `LC_ALL=C.UTF-8` the scan works. Containers often have no locale set. The exception comes from `JvmExtractor.run`, where it makes the path of each file. Found by the review of the fix for [[ISS-077-one-unreadable-kotlin-file-stops-the-whole-scan]].

**Options.**
1. Start the `jvm` extractor with a UTF-8 locale (`LC_ALL=C.UTF-8`) when the current one is not UTF-8. (Recommended: the file is then scanned.) Whether every system has such a locale must be checked, macOS for example.
2. Skip such a file, name it and count one error of its language.
3. Name the locale as the reason in the message and stop as today.

**Resolution.** Open.
