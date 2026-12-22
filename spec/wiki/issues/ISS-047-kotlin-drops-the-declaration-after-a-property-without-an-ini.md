---
id: ISS-047
type: issue
title: Kotlin drops the declaration after a property without an initialiser
status: resolved
created: 2026-12-22
updated: 2026-12-22
sources: []
related: ["[[FR-060-map-kotlin-declarations-to-model-elements]]", "[[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]]", "[[ISS-040-kotlin-resolves-calls-against-a-local-after-its-block-ends]]", "[[ISS-046-how-should-extractor-tests-compare-equivalent-source-forms]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Kotlin drops the declaration after a property without an initialiser

**What's unresolved.** How should the Kotlin scanner end a property that has a type and nothing after it, so that the next declaration keeps its own node?

**Affects.** [[FR-060-map-kotlin-declarations-to-model-elements]], [[FR-004-analyse-kotlin-by-name]], [[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]], [[ISS-040-kotlin-resolves-calls-against-a-local-after-its-block-ends]], [[ISS-046-how-should-extractor-tests-compare-equivalent-source-forms]].

**Context / evidence.** [Reviewed extractors/jvm/src/depviewer/KotlinDeclarations.java](https://github.com/flbaue/depviewer/blob/14132defdedfa5aa2afcb8094c7693a2f00af0b7/extractors/jvm/src/depviewer/KotlinDeclarations.java). Scan this file:

```kotlin
package a
abstract class Late {
    lateinit var z: String
    private fun lost() = Dep()
}
class Dep
```

`Late.lost` has no node, and its dependency on `Dep` starts at `Late.z`. The scan reports no error. The same happens in an interface (`val a: String`), with an `expect val` at the top level, when the lost declaration is a property, and with an empty line between the two. An initialiser, a getter or a `;` after the type avoids it. `declareProp` takes the end of the type as the start of the initialiser, and `declEnd` does not check whether a declaration starts at that first token.

**Options.**
1. End the property at its type when the next token starts a declaration on a new line. Test each form above. Models of Kotlin projects gain the missing declarations, so the pull request says that baselines and saved views can show them as new.
2. Document the gap and leave it to the Kotlin compiler analysis of [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]. Scans by name keep losing declarations.

**Recommendation.** Option 1. It is a small fix of specified behaviour.

**Resolution.** The maintainer chose option 1 on 2026-12-22. A property ends at its type when a declaration starts on the next line. The step `kotlin` of `scripts/check.sh` tests each form above.
