---
id: ISS-187
type: issue
title: The context has no external interface for the Kotlin compiler
status: resolved
created: 2026-12-26
updated: 2027-01-02
sources: []
related: ["[[CTX-001-depviewer-context]]"]
tags: [issue]
severity: minor
kind: gap
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# The context has no external interface for the Kotlin compiler

**What's unresolved.** A scan of Kotlin code needs a Kotlin compiler from outside depviewer. Should it be an external interface like the other toolchains?

**Affects.** [[CTX-001-depviewer-context]], [[EIF-002-jdk]], [[BB-011-jvm-extractor]], [[CC-002-extractor-contract]].

**Context / evidence.** Read on 2026-12-26 at commit `507c1dc`.

- [[CTX-001-depviewer-context]] lists the toolchains that resolve references: [[EIF-002-jdk]], [[EIF-003-node-js-with-the-typescript-compiler]], [[EIF-004-dart-sdk-with-the-dart-analyzer]] and [[EIF-007-go-toolchain-with-go-packages]]. The Kotlin compiler is missing, so the context diagram, which is projected from these pages, does not show it either.
- Since [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] the compiler comes from the user's machine: from `DEPVIEWER_KOTLIN`, the cache of Gradle or Maven, or the `PATH` ([[DR-004-kotlin-is-analysed-by-the-project-s-kotlin-compiler]]). [[CC-002-extractor-contract]] calls it "a second toolchain".
- [[EIF-002-jdk]] describes only the exchange with `javac`, and no external interface names the caches of Gradle and Maven, which a scan now reads.

**Options.**
1. Add an external interface for the Kotlin compiler 2.2 to 2.5, with the Kotlin sources and the classpath going out and the resolved declarations and references coming back, and list it in [[CTX-001-depviewer-context]]. (Recommended: every other toolchain has its own page.) [[CTX-001-depviewer-context]] is `accepted`, so the edit sets it back to `review`.
2. Extend [[EIF-002-jdk]] to "JDK and Kotlin compiler", because both run in the process of [[BB-011-jvm-extractor]]. The two have different version ranges, and a missing one has different consequences.

**Resolution.** Option 1, decided by the maintainer on 2027-01-02: [[EIF-008-kotlin-compiler]] is the external interface, and [[CTX-001-depviewer-context]] lists it. That page is back in `review`.
