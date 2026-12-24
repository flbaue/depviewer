---
id: ISS-042
type: issue
title: Parentheses turn JavaScript and TypeScript calls into accesses
status: resolved
created: 2026-12-22
updated: 2026-12-24
sources: []
related: ["[[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]]", "[[ISS-046-how-should-extractor-tests-compare-equivalent-source-forms]]", "[[ISS-139-calls-through-a-type-assertion-count-as-accesses]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Parentheses turn JavaScript and TypeScript calls into accesses

**What's unresolved.** Should redundant parentheses affect a rule that filters calls?

**Affects.** [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** [Reviewed extractors/typescript/extract.mjs](https://github.com/flbaue/depviewer/blob/b5063298a0e98c45abd997dee37e7f7e7e9110e5/extractors/typescript/extract.mjs#L282-L296). Import a function named work. Compare `work()` with `(work)()`. TypeScript 5.9.3 emitted `call` for the first and `access` for the second in both languages. The classifier looks only at the immediate parent. A call-only rule misses the wrapped invocation.

**Options.**
1. Skip parentheses when locating the callee. Check that `const f = (work)` still counts as access.
2. Use the resolved call signature to identify the declaration. Check overloads and indirect calls before changing the target selection.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]] states it. `test/checks/typescript.py` tests it, and that `const held = (work)` stays an access.
