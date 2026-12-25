---
id: ISS-093
type: issue
title: Kotlin loses extensions on literals and inferred values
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

# Kotlin loses extensions on literals and inferred values

**What's unresolved.** When may a call on a receiver of unknown type link to an extension?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[QR-004-no-dependency-is-invented]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21. With `fun String.sx()`, `s.sx()` links when `s` is declared as `String`. `"a".sx()` and `s.trim().sx()` do not. `listOf(1).lx()` and an extension on `Any` behave the same.

**Options.**
1. Give literals their type. For an unknown receiver, link the extension when exactly one visible declaration has that name. This is a guess that a library member of the same name can prove wrong. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
