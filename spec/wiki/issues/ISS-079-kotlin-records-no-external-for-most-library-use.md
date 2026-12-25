---
id: ISS-079
type: issue
title: Kotlin records no external for most library use
status: resolved
created: 2026-12-24
updated: 2026-12-25
sources: []
related: ["[[BB-008-kotlin-scanner]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-25
---

# Kotlin records no external for most library use

**What's unresolved.** Which uses of a library does the Kotlin scanner record as externals?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[FR-029-check-the-code-against-architecture-rules]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21, the main case twice. Only capitalised names with an explicit import and a short built-in list become externals. The model has nothing for:
- imported library functions (`runBlocking`, `transaction`)
- names from a star import, also as a supertype (`class X : Table()` with `import org.jetbrains.exposed.sql.*`)
- `java.lang` names (`System`, `Thread`)
- fully qualified names (`java.time.Instant.now()`)

A Kotlin function that calls an imported `transaction { }` and `DriverManager` from `java.sql.*` has 0 dependencies. With the rule `forbid dom -> ext:java.sql.**, ext:org.jetbrains.**`, `check` exits 0. A Java class with the same star import exits 1. The code is in `extractors/jvm/src/depviewer/KotlinTypes.java:230-251` and `extractors/jvm/src/depviewer/KotlinScanner.java:381-389`.

**Options.**
1. Record an import that matches no declaration of the project as an external when its name is used. For a star import, record the package when an unresolved capitalised name is used. Resolve JDK names against the running JDK. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. A library must be on the classpath for this. Without it, its names stay unresolved, and the scan reports itself as incomplete with the cause `kotlin-library-missing`. The maintainer suggested on 2026-12-25 to close such Issues as outdated.
