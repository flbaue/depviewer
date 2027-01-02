---
id: ISS-196
type: issue
title: Kotlin facade name reimplementation may diverge from the compiler
status: open
created: 2026-12-28
updated: 2027-01-02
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

# Kotlin facade name reimplementation may diverge from the compiler

**What's unresolved.** `Source.facadeName()` in the Kotlin plugin reimplements the Kotlin compiler's algorithm for naming file facade classes. If the compiler's algorithm differs for edge-case file names, the stubs written for javac would use wrong class names, breaking Java-to-Kotlin linking. Is the reimplementation verified against the compiler for all edge cases?

**Affects.** [[BB-011-jvm-extractor]], [[BB-008-kotlin-scanner]], [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Context / evidence.** Reviewed on 2026-12-28 at commit `06a6834`.

In [`extractors/jvm/kotlin/src/Source.kt:75-79`](https://github.com/flbaue/depviewer/blob/06a6834a4622d0e201476b28588899766faf00fe/extractors/jvm/kotlin/src/Source.kt#L75-L79):

```kotlin
fun facadeName(file: String): String {
    val base = file.removeSuffix(".kt").map { if (it.isJavaIdentifierPart()) it else '_' }.joinToString("")
    return (if (base.isEmpty()) "" else if (base[0].isJavaIdentifierStart()) base.replaceFirstChar { it.uppercaseChar() } else "_$base") + "Kt"
}
```

This is used when the file does not have a `@JvmName` annotation:

```kotlin
val facade: String = fir.annotations.stringArgument("kotlin.jvm.JvmName", session) ?: facadeName(File(path).name)
```

The same logic is also reimplemented independently in [`SkippedKotlin.java`](https://github.com/flbaue/depviewer/blob/06a6834a4622d0e201476b28588899766faf00fe/extractors/jvm/src/depviewer/SkippedKotlin.java):

```java
String facade = f.file.getFileName().toString().replaceFirst("\\.kt$", "").replaceAll("[^\\p{javaJavaIdentifierPart}]", "_") + "Kt";
facade = Character.toUpperCase(facade.charAt(0)) + facade.substring(1);
```

Note that `SkippedKotlin.java` does **not** handle the case where the first character is not a Java identifier start (it does not prepend `_`), so the two implementations already disagree for files like `123.kt`:

- `Source.facadeName("123.kt")` → `_123Kt` (prepends `_`)
- `SkippedKotlin` facade → `123Kt` (no `_` prefix, and `Character.toUpperCase('1')` is `1`)

Edge cases where the compiler's actual algorithm may differ:

- Files starting with a digit: `123.kt` → compiler may produce `_123Kt` or something else
- Files with `$` in the name: `foo$bar.kt`
- Files with Unicode characters that are Java identifier parts but not ASCII
- Very long file names
- Files named exactly `.kt` (empty base)

The stub comparison test (`test/checks/kotlinstubs/KotlinStubs.java`) compares stubs with the compiler's output, but it is not clear whether facade naming for edge-case file names is covered.

Confirmed on 2027-01-02 by reading the [compiler's code](https://github.com/JetBrains/kotlin/blob/v2.2.0/core/compiler.common/src/org/jetbrains/kotlin/name/NameUtils.kt) of Kotlin 2.2.0, not by a scan. It replaces every character that is no letter or digit with `_`, and an empty name becomes `_`:

| File | Compiler | `Source.facadeName()` | `SkippedKotlin` |
|---|---|---|---|
| `foo$bar.kt` | `Foo_barKt` | `Foo$barKt` | `Foo$barKt` |
| `.kt` | `_Kt` | `Kt` | `Kt` |
| `123.kt` | `_123Kt` | `_123Kt` | `123Kt` |

**Options.**
1. Add edge-case file names to the stub comparison test and fix any divergences found. (Recommended: verifies the reimplementation against the source of truth.)
2. Ask the compiler for the facade name directly via its internal APIs, instead of reimplementing. May not be stable across compiler versions.
3. Document the known edge cases where the reimplementation may differ.

**Resolution.** Open.
