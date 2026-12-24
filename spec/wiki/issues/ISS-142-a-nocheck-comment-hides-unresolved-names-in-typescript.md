---
id: ISS-142
type: issue
title: A nocheck comment hides unresolved names in TypeScript
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]", "[[ISS-043-javascript-can-report-zero-errors-for-an-unresolved-call]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A nocheck comment hides unresolved names in TypeScript

**What's unresolved.** Do unresolved names count in a `.ts` file with `// @ts-nocheck`?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]], [[ISS-043-javascript-can-report-zero-errors-for-an-unresolved-call]], [[FR-119-count-errors-per-language-and-mark-incomplete-languages]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. Such a file reports 0 errors for a name that nobody declares. The same code in JavaScript counts one, as [[ISS-043-javascript-can-report-zero-errors-for-an-unresolved-call]] settled.

**Options.**
1. Count unresolved names in such a file as in unchecked JavaScript. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
