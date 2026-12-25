---
id: ISS-097
type: issue
title: Kotlin file names with a dash or dot give the wrong facade class
status: resolved
created: 2026-12-24
updated: 2026-12-25
sources: []
related: ["[[BB-008-kotlin-scanner]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-25
---

# Kotlin file names with a dash or dot give the wrong facade class

**What's unresolved.** Which class name does a file with top-level functions get?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-060-map-kotlin-declarations-to-model-elements]], [[FR-062-link-java-references-to-kotlin-declarations]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21. Kotlin compiles `my-utils.kt` to `My_utilsKt` and `Plat.android.kt` to `Plat_androidKt`. The scanner keeps the dash and the dot, so Java references to these functions stay unresolved. Kotlin Multiplatform projects use the second pattern. The code is in `extractors/jvm/src/depviewer/KotlinDeclarations.java:37-38`.

**Options.**
1. Replace characters that Java does not allow in a name with `_`, as the Kotlin compiler does. The key `T:<module>:<qualified name>` of such functions changes ([[CON-006-persisted-view-keys-keep-their-meaning]]). (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
