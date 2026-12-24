---
id: ISS-079
type: issue
title: Kotlin records no external for most library use
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-008-kotlin-scanner]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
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

**Resolution.** Open.
