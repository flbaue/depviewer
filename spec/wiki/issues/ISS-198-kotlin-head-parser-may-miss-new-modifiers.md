---
id: ISS-198
type: issue
title: Kotlin Head.start() parser may miss new modifiers in future compiler versions
status: open
created: 2026-12-28
updated: 2026-12-28
sources: []
related: ["[[BB-011-jvm-extractor]]", "[[BB-008-kotlin-scanner]]", "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Kotlin Head.start() parser may miss new modifiers in future compiler versions

**What's unresolved.** The `Head` object in the Kotlin plugin hand-parses source text to find where a declaration starts, using a hardcoded list of Kotlin modifiers. When Kotlin adds a new modifier, the parser will not recognise it and will report incorrect line numbers for declarations that use it. Should the parser rely on compiler-provided offsets instead?

**Affects.** [[BB-011-jvm-extractor]], [[BB-008-kotlin-scanner]], [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Context / evidence.** Reviewed on 2026-12-28 at commit `06a6834`.

In [`extractors/jvm/kotlin/src/Declarations.kt:60-110`](https://github.com/flbaue/depviewer/blob/06a6834a4622d0e201476b28588899766faf00fe/extractors/jvm/kotlin/src/Declarations.kt#L60-L110):

```kotlin
object Head {
    private val modifiers = setOf("public", "private", "protected", "internal", "open", "abstract", "final", "sealed", "override",
        "data", "inner", "enum", "annotation", "companion", "const", "lateinit", "suspend", "inline", "infix", "operator", "tailrec",
        "external", "expect", "actual", "value", "noinline", "crossinline", "vararg")

    fun start(text: String, from: Int, to: Int): Int {
        var i = from
        while (true) {
            i = Source.skipSpace(text, i)
            if (i >= to) return from
            if (text[i] == '@') { i = annotation(text, i, to); continue }
            if (text.startsWith("context", i)) { ... }  // special-cased
            var end = i
            while (end < to && text[end].isJavaIdentifierPart()) end++
            val next = Source.skipSpace(text, end)
            if (text.substring(i, end) !in modifiers || next >= to || !text[next].isJavaIdentifierStart() && text[next] !in "`@") return i
            i = end
        }
    }
    ...
}
```

The parser skips over modifiers, annotations, and `context(...)` parameter lists to find the start of the declaration proper (used for accurate line numbers in the model). The modifier list is hardcoded. `context` is special-cased because it takes a parameter list.

If a future Kotlin version adds a new soft keyword modifier (as it did with `data`, `sealed`, `value`, `context`), declarations using it would get wrong line numbers — the parser would stop at the unknown modifier instead of skipping past it. The line number would point to the modifier rather than the declaration keyword.

The plugin is compiled per version group (2.2, 2.3, 2.4) with a `Compat.kt` for each, so a new modifier in a new Kotlin version could be handled in the appropriate `Compat.kt`. But the modifier list is in the shared `Declarations.kt`, not in the version-specific files.

**Options.**
1. Move the modifier list into the version-specific `Compat.kt` files, so each supported Kotlin version has its own list. (Recommended: matches the existing pattern for version-specific behaviour.)
2. Use the compiler's own source offsets for the declaration keyword instead of re-parsing. May not be available for all declaration types.
3. Add a test that validates line numbers against the compiler for each supported version, catching new modifiers when they appear.

**Resolution.** Open.
