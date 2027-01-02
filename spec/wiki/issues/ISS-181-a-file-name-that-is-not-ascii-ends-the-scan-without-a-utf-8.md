---
id: ISS-181
type: issue
title: A file name that is not ASCII ends the scan without a UTF-8 locale
status: open
created: 2026-12-24
updated: 2027-01-02
sources: []
related: ["[[ISS-200-six-issue-pages-have-no-inbound-links]]", "[[ISS-194-jvm-extractor-catches-only-failed-exception]]"]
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

Tested again on 2027-01-02 at commit `0365ca3d` with JDK 21 on Linux:

- The path of the project's folder ends the scan in the same way, for example `Prüfung/`.
- It also happens with a locale that is set but not installed, for example `LC_ALL=de_DE.UTF-8`.
- Without a UTF-8 locale and with such a character in the path of depviewer's cache folder, Java does not find `depviewer.JvmExtractor`. In this state a user named `jürgen` cannot scan Java or Kotlin.
- Go and TypeScript files with such names scan without a UTF-8 locale. Umlauts inside a Java file do no harm.
- `LC_ALL=C.UTF-8` makes each case work and is the workaround until the fix. The Java option `-Dsun.jnu.encoding=UTF-8` has no effect.
- Not tested: macOS, Windows, other JDK versions and a system without `C.UTF-8`.

**Options.**
1. Start the `jvm` extractor with a UTF-8 locale (`LC_ALL=C.UTF-8`) when the current one is not UTF-8. (Recommended: the file is then scanned.) Whether every system has such a locale must be checked, macOS for example.
2. Skip such a file, name it and count one error of its language.
3. Name the locale as the reason in the message and stop as today.

**Resolution.** Decided by the maintainer on 2027-01-02, not built yet. The Issue stays open until it is.

1. When Java does not run with UTF-8, the core starts the `jvm` extractor with `LC_ALL=C.UTF-8` (option 1). A system whose locale works keeps it.
2. When `C.UTF-8` does not work either and Java cannot read a path, the scan stops with one sentence that names the cause and the fix (option 3), not with a Java exception. A scan with only ASCII paths still works.

This also covers [[ISS-194-jvm-extractor-catches-only-failed-exception]], which asked for a message instead of a stack trace.

The change for this still updates the requirements it affects.
