---
id: ISS-010
type: issue
title: Name-based Kotlin can miss or misplace violations
status: resolved
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-012-spec-kotlin-support]]", "[[SRC-009-supported-languages]]"]
related: ["[[FR-004-analyse-kotlin-by-name]]", "[[FR-029-check-the-code-against-architecture-rules]]", "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[ISS-004-should-name-based-violations-fail-the-build-by-default]]", "[[FR-061-resolve-kotlin-names-in-a-fixed-order]]", "[[ISS-040-kotlin-resolves-calls-against-a-local-after-its-block-ends]]", "[[ISS-047-kotlin-drops-the-declaration-after-a-property-without-an-ini]]", "[[ISS-048-kotlin-loses-calls-to-an-extension-on-a-type-alias]]", "[[ISS-049-an-ambiguous-kotlin-call-drops-guessed-links-after-it]]", "[[ISS-050-kotlin-drops-an-object-on-the-line-after-a-property-s-equals]]", "[[ISS-051-kotlin-follows-a-type-alias-of-an-alias-only-one-step]]", "[[ISS-052-an-ambiguous-kotlin-member-is-guessed-among-the-class-s-prop]]", "[[ISS-053-kotlin-loses-calls-to-an-extension-imported-under-another-na]]", "[[ISS-054-kotlin-reads-a-nested-library-class-as-its-outer-class]]", "[[ISS-055-kotlin-reads-the-type-arguments-of-an-alias-only-roughly]]", "[[ISS-056-kotlin-drops-an-object-on-the-line-after-an-operator-or-else]]", "[[ISS-057-kotlin-takes-an-annotation-inside-a-type-or-value-for-the-ty]]"]
tags: [issue]
severity: major
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-11-27
---

# Name-based Kotlin can miss or misplace violations

**What's unresolved.** Until exact Kotlin exists, overloaded names link to the first match and inferred types are not resolved, so violations in Kotlin code can be wrong or missing.

**Affects.** [[FR-004-analyse-kotlin-by-name]], [[FR-029-check-the-code-against-architecture-rules]], [[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]].

**Context / evidence.** Known limits in [[SRC-012-spec-kotlin-support]] and [[SRC-009-supported-languages]].

**Options.**
1. Mark them `exact: false` and decide their default in [[ISS-004-should-name-based-violations-fail-the-build-by-default]].
2. Prioritise [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] before the rules ship.

**Resolution.** Option 1, decided by the maintainer on 2026-11-27: accepted. Rules ship in `m1-rules-and-check` with `exact: false` on Kotlin violations, which fail like exact ones ([[ISS-004-should-name-based-violations-fail-the-build-by-default]]), and wrong ones go into the baseline. [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] stays in `m4-more-languages`. Noted in [[BB-008-kotlin-scanner]].
