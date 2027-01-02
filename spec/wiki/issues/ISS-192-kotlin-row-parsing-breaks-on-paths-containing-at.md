---
id: ISS-192
type: issue
title: Kotlin row parsing breaks on paths containing @
status: wontfix
created: 2026-12-28
updated: 2027-01-02
sources: []
related: ["[[BB-011-jvm-extractor]]", "[[BB-008-kotlin-scanner]]", "[[CC-002-extractor-contract]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# Kotlin row parsing breaks on paths containing @

**What's unresolved.** The Kotlin scanner extracts file paths from plugin rows using `lastIndexOf('@')`. A source file whose path contains `@` would be parsed incorrectly, causing rows to be attributed to the wrong file or dropped. Should the row format carry the file path in a dedicated field?

**Affects.** [[BB-011-jvm-extractor]], [[BB-008-kotlin-scanner]], [[CC-002-extractor-contract]].

**Context / evidence.** Reviewed on 2026-12-28 at commit `06a6834`.

In [`extractors/jvm/src/depviewer/KotlinScanner.java:160-164`](https://github.com/flbaue/depviewer/blob/06a6834a4622d0e201476b28588899766faf00fe/extractors/jvm/src/depviewer/KotlinScanner.java#L160-L164):

```java
Path file = Path.of(row[0].equals("jvm") || row[0].equals("file") ? row[1] 
    : row[1].substring(0, row[1].lastIndexOf('@'))).normalize();
```

For `"decl"` and `"ref"` rows, the file path is embedded as `path@offset` in `row[1]`. The code uses `lastIndexOf('@')` to strip the offset. If a directory or file name contains `@` (legal on Linux and macOS, e.g. `src/main/kotlin/foo@bar/Baz.kt`), the substring would cut at the wrong `@`, producing an incorrect path. The rows would then be attributed to a non-existent file and silently dropped by the `counts.test(file)` filter.

The plugin writes the key as `"$path@${startOffset}"` in [`Source.kt`](https://github.com/flbaue/depviewer/blob/06a6834a4622d0e201476b28588899766faf00fe/extractors/jvm/kotlin/src/Source.kt) (`Source.key()`), so the `@` separator is baked into the row format.

**Options.**
1. Add a dedicated field for the file path in `decl` and `ref` rows, separate from the declaration key. (Recommended: removes the parsing fragility entirely.)
2. Escape `@` in paths when writing rows and unescape when reading. Fragile if the escape itself is ever wrong.
3. Document that paths containing `@` are not supported. Least work, but a silent wrong-result risk remains.

**Resolution.** Closed by the maintainer on 2027-01-02, because the claim is wrong. Read at commit `60bcbe6`: `Source.key()` writes `path@offset`, and the offset is a number. The last `@` is therefore always the separator, and `lastIndexOf('@')` returns the full path, also for `foo@bar/Baz.kt`.
