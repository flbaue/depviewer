---
id: ISS-048
type: issue
title: Kotlin loses calls to an extension on a type alias
status: resolved
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[FR-061-resolve-kotlin-names-in-a-fixed-order]]", "[[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]]", "[[ISS-046-how-should-extractor-tests-compare-equivalent-source-forms]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Kotlin loses calls to an extension on a type alias

**What's unresolved.** Should a call to an extension function declared on a type alias link to it, as a call to one declared on the class does?

**Affects.** [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[FR-004-analyse-kotlin-by-name]], [[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]], [[ISS-046-how-should-extractor-tests-compare-equivalent-source-forms]].

**Context / evidence.** [Reviewed extractors/jvm/src/depviewer/KotlinScanner.java](https://github.com/flbaue/depviewer/blob/14132defdedfa5aa2afcb8094c7693a2f00af0b7/extractors/jvm/src/depviewer/KotlinScanner.java). Scan this file:

```kotlin
package a
class Foo
typealias Bar = Foo
fun Bar.ext() { }
class U {
    fun u(b: Bar) { b.ext() }
    fun v(f: Foo) { f.ext() }
}
```

Neither call has an edge to `ext`, and the scan reports no error. The extension is recorded as a member of the alias, while `lookup` goes straight to the alias's target. [[FR-131-keep-classes-with-the-same-name-in-different-source-sets]] handles only an alias that has copies in several source sets, such as an `actual typealias`.

**Options.**
1. Record the extension on the alias's target. If the target is a library class, record it only for uses through the alias or an import, or every call of that name on the class would link to it. Test both.
2. Document the gap and leave it to the Kotlin compiler analysis of [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Recommendation.** Option 1, together with [[ISS-047-kotlin-drops-the-declaration-after-a-property-without-an-ini]].

**Resolution.** The maintainer chose option 1 on 2026-12-22. [[FR-061-resolve-kotlin-names-in-a-fixed-order]] states the rule and goes back to `review`. An import counts only by name, not `import a.*`. For an alias of a function type or of a library type of a project type, such as `List<Item>` or `Item.() -> Unit`, only a use through the alias counts, not an import: the scanner reads both as `Item`, so a call on an `Item` would link as well. Aliases with copies in several source sets work as before. The step `kotlin` of `scripts/check.sh` tests both cases.
