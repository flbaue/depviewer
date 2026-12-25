---
id: ISS-086
type: issue
title: Kotlin constructor parameters are unknown in initialisers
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

# Kotlin constructor parameters are unknown in initialisers

**What's unresolved.** Do plain constructor parameters count as names in `init`, property initialisers and super arguments?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21. `class C(d: Dep) { val z = d.go(); init { d.go() } }` has no `call` edge to `Dep.go()`. The argument of a super constructor, `: Par2(d.go())`, has none either. With `val d: Dep` it works. Classes with injected dependencies often have this form. The code is in `extractors/jvm/src/depviewer/KotlinDeclarations.java:235-258`.

**Options.**
1. Add the parameters of the primary constructor to the scope of these three places. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
