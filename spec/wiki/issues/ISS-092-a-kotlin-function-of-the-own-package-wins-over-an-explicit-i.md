---
id: ISS-092
type: issue
title: A Kotlin function of the own package wins over an explicit import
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

# A Kotlin function of the own package wins over an explicit import

**What's unresolved.** Which declaration wins when a file imports a function that its package also declares?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[QR-004-no-dependency-is-invented]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21. Package `a` declares `util()`, and a file of `a` has `import b.util`. Its call links to `a.util`. Kotlin gives explicit imports priority. The order in item 5 of [[FR-061-resolve-kotlin-names-in-a-fixed-order]] is the same as in `extractors/jvm/src/depviewer/KotlinScanner.java:250-261`, so the requirement needs the correction too.

**Options.**
1. Look up explicit imports first, in the code and in [[FR-061-resolve-kotlin-names-in-a-fixed-order]]. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. [[FR-061-resolve-kotlin-names-in-a-fixed-order]], which had the wrong order, is deprecated. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
