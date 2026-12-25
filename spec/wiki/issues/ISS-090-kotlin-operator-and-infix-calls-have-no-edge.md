---
id: ISS-090
type: issue
title: Kotlin operator and infix calls have no edge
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

# Kotlin operator and infix calls have no edge

**What's unresolved.** Should an operator link to the function that declares it?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21. None of these gives a `call` edge to the declaration: `x + y`, `x[1]`, `x()`, `1 in x`, a member `x join y`, destructuring to `component1`, `>` with an extension `compareTo`, and `by Del()` with `getValue`. [[ISS-044-dart-omits-calls-to-overloaded-operators]] settled the same question for Dart. The documentation does not name the limit for Kotlin.

**Options.**
1. Link the operator when the type of its left operand is known. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
