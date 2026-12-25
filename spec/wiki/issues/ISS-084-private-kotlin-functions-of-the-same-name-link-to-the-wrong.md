---
id: ISS-084
type: issue
title: Private Kotlin functions of the same name link to the wrong file
status: resolved
created: 2026-12-24
updated: 2026-12-25
sources: []
related: ["[[BB-008-kotlin-scanner]]", "[[ISS-064-the-order-of-folders-on-disk-decides-the-order-of-the-model]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-25
---

# Private Kotlin functions of the same name link to the wrong file

**What's unresolved.** Which declaration does a call mean when two files of a package declare a private function of that name?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[QR-004-no-dependency-is-invented]], [[ISS-064-the-order-of-folders-on-disk-decides-the-order-of-the-model]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21, the main case twice. `A.kt` and `B.kt` in package `p` each declare `private fun helper()`. `inA()` in `A.kt` links to the `helper()` of `B.kt`. When the order of the files in the request changes, `inB()` links to `A.kt` instead. The order of folders on disk ([[ISS-064-the-order-of-folders-on-disk-decides-the-order-of-the-model]]) therefore changes edges, not only their order. `extractors/jvm/src/depviewer/KotlinScanner.java:250` takes the first match of the package and checks neither the file nor the visibility.

**Options.**
1. Prefer declarations of the same file and skip private ones of other files. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
