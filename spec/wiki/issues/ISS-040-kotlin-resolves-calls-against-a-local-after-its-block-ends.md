---
id: ISS-040
type: issue
title: Kotlin resolves calls against a local after its block ends
status: resolved
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[FR-004-analyse-kotlin-by-name]]", "[[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]]", "[[ISS-046-how-should-extractor-tests-compare-equivalent-source-forms]]", "[[ISS-047-kotlin-drops-the-declaration-after-a-property-without-an-ini]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Kotlin resolves calls against a local after its block ends

**What's unresolved.** When should the name resolver restore a shadowed receiver?

**Affects.** [[FR-004-analyse-kotlin-by-name]], [[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]].

**Context / evidence.** [Reviewed extractors/jvm/src/depviewer/KotlinScanner.java](https://github.com/flbaue/depviewer/blob/b5063298a0e98c45abd997dee37e7f7e7e9110e5/extractors/jvm/src/depviewer/KotlinScanner.java#L285-L322). Give First and Second a `fun run() = 1` each. Scan `fun action(x: First) { if (true) { val x = Second(); x.run() }; x.run() }`. The bundled Kotlin parser linked both calls to Second.run. The final call belongs to First.run. The variable map keeps the inner binding after the closing brace.

**Options.**
1. Track nested scopes and restore the parameter on exit. Verify one call to each target on its own line.
2. Drop uncertain bindings after shadowing and report the missing resolution. This avoids spurious calls but loses known targets.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. [[FR-061-resolve-kotlin-names-in-a-fixed-order]] states it. The step `kotlin` of `scripts/check.sh` tests blocks, lambdas, loops, `catch`, `when` and local functions.
