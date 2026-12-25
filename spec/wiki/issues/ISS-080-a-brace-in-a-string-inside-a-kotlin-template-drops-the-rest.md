---
id: ISS-080
type: issue
title: A brace in a string inside a Kotlin template drops the rest of the file
status: resolved
created: 2026-12-24
updated: 2026-12-25
sources: []
related: ["[[BB-008-kotlin-scanner]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-25
---

# A brace in a string inside a Kotlin template drops the rest of the file

**What's unresolved.** How should the Kotlin lexer find the end of a `${...}` template?

**Affects.** [[BB-008-kotlin-scanner]], [[FR-004-analyse-kotlin-by-name]], [[FR-060-map-kotlin-declarations-to-model-elements]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with JDK 21, the main case twice.

```kotlin
class Item(val name: String)
fun tmpl(l: List<Item>) = "${l.joinToString("{") { it.name } } tail"
class After
fun afterTmpl() = After()
```

The model has no `After` and no `afterTmpl()`, and the scan reports 0 errors. Everything below such a line is lost. `"${"{"}"` and `"${m["}"]}"` do the same. The template loop of `ktLex` in `extractors/jvm/src/depviewer/KotlinTokens.java` counts braces without skipping nested strings and characters.

**Options.**
1. Lex the template recursively up to its closing brace. Count an error when brackets do not match at the end of the file. (Recommended.)
2. Leave it to [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] and name the limit in `docs/languages.md`. No code changes, but the results stay wrong until then.

**Resolution.** Outdated: it only concerned the analysis by name, which [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] replaced with the Kotlin compiler. The examples above give the right links in a scan with Kotlin 2.4.0 on 2026-12-25 at commit `3c0cb2b`. Closed on the maintainer's word of 2026-12-25 that such Issues are outdated.
