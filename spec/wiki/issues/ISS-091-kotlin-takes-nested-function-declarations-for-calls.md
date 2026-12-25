---
id: ISS-091
type: issue
title: Kotlin takes nested function declarations for calls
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

# Kotlin takes nested function declarations for calls

**What's unresolved.** How should the scanner treat a function declared inside another declaration?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[QR-004-no-dependency-is-invented]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21. Each of these gives a `call` edge that the code does not have:
- `Runner.start()` holds `object : Runnable { override fun run() {} }`: an edge to `Runner.run()`
- a local `fun boom() {}`: an edge to the top-level `boom`
- the `override fun q()` of an enum entry: an edge to `En.q()`

`extractors/jvm/src/depviewer/KotlinScanner.java:315` skips only the name of the declaration it reads.

**Options.**
1. Skip every name that follows `fun`, and register local functions as locals. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
