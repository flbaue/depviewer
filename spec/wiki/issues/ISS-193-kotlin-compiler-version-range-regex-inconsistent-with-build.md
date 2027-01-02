---
id: ISS-193
type: issue
title: Kotlin compiler version range regex is inconsistent with build()
status: open
created: 2026-12-28
updated: 2027-01-02
sources: []
related: ["[[BB-011-jvm-extractor]]", "[[FR-164-report-when-kotlin-is-read-with-another-version]]", "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]"]
tags: [issue]
severity: minor
kind: contradiction
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Kotlin compiler version range regex is inconsistent with build()

**What's unresolved.** `KotlinCompiler.inRange()` accepts version strings that `KotlinCompiler.build()` then rejects, and vice versa. A version can be "in range" but have no plugin build, or the parsing can throw on unexpected formats. Should the two methods agree on which versions are supported?

**Affects.** [[BB-011-jvm-extractor]], [[FR-164-report-when-kotlin-is-read-with-another-version]], [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Context / evidence.** Reviewed on 2026-12-28 at commit `06a6834`.

In [`extractors/jvm/src/depviewer/KotlinCompiler.java:55-68`](https://github.com/flbaue/depviewer/blob/06a6834a4622d0e201476b28588899766faf00fe/extractors/jvm/src/depviewer/KotlinCompiler.java#L55-L68):

```java
static boolean inRange(String version) { return version.matches("2\\.[2-5](\\D.*)?"); }

static String build(String version) {
    if (!inRange(version)) return null;
    String[] p = version.split("[.-]");
    try {
        int minor = Integer.parseInt(p[1]), patch = p.length > 2 ? Integer.parseInt(p[2]) : 0;
        return minor >= 4 ? "2.4" : minor == 3 && patch >= 20 ? "2.3" : "2.2";
    } catch (NumberFormatException e) {
        return null;
    }
}
```

The regex `2\.[2-5](\D.*)?` matches any string starting with `2.2` through `2.5` followed by a non-digit. This includes:

| Version string | `inRange()` | `build()` | Problem |
|---|---|---|---|
| `2.2` | true | `2.2` | OK |
| `2.2.0` | true | `2.2` | OK |
| `2.3.20` | true | `2.3` | OK |
| `2.4.0` | true | `2.4` | OK |
| `2.5.0` | true | `2.4` | OK (2.5 uses the 2.4 plugin) |
| `2.2-SNAPSHOT` | true | null | In range but no build; `NumberFormatException` on `SNAPSHOT` |
| `2.3-RC1` | true | null | In range but no build; `NumberFormatException` on `RC1` |
| `2.2a` | true | null | In range but no build; `NumberFormatException` on `a` |
| `2.10` | false | null | Correctly rejected (minor 10 > 5) |

A pre-release version like `2.3-RC1` passes `inRange()` but `build()` returns null because `Integer.parseInt("RC1")` throws. The caller in `KotlinScanner.declareAll()` checks `build()` first and skips with a log message, so the user sees "is not supported" for a version that `inRange()` says is supported. The `supported` list reported in the fragment (built from `inRange()`) would also include versions that cannot actually be used.

Read again on 2027-01-02 at commit `60bcbe6`: the two differ only for a version without a patch number, such as `2.3-RC1`. Kotlin names its releases `2.3.0-RC1`, which both accept, so the severity is minor.

**Options.**
1. Make `inRange()` stricter so it only accepts versions that `build()` can parse (e.g. require numeric minor and patch). (Recommended: one source of truth for what is supported.)
2. Make `build()` more lenient, extracting numbers from non-numeric suffixes. More complex, and pre-release compilers may behave differently anyway.
3. Document that pre-release and non-standard version strings are not supported, and make the log message clearer.

**Resolution.** Open.
