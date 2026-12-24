---
id: ISS-041
type: issue
title: Bracket calls and destructuring lose method dependencies
status: resolved
created: 2026-12-22
updated: 2026-12-24
sources: []
related: ["[[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]]", "[[ISS-046-how-should-extractor-tests-compare-equivalent-source-forms]]", "[[ISS-118-exported-destructured-constants-lose-their-file]]", "[[ISS-138-destructured-parameters-lose-the-member]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Bracket calls and destructuring lose method dependencies

**What's unresolved.** How should JavaScript and TypeScript retain the original member across literal lookup and local binding?

**Affects.** [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** [Reviewed extractors/typescript/extract.mjs](https://github.com/flbaue/depviewer/blob/b5063298a0e98c45abd997dee37e7f7e7e9110e5/extractors/typescript/extract.mjs#L298-L348). Import `class Service { static run() { return 1 } }` from another file. In separate functions compare `Service.run()`, `Service["run"]()` and `const {run} = Service; return run()`. With TypeScript 5.9.3 in both languages only the first emitted a call to Service.run. The other functions retained just the class reference.

**Options.**
1. Resolve literal keys and follow immutable destructured bindings to their member. Check renamed bindings and avoid guessing dynamic keys.
2. Record the member access at destructuring and restrict call detection to direct and literal member calls. Call-only rules still miss the local invocation.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]] states it. `test/checks/typescript.py` tests renamed constants, a dynamic key and a `let`, which is not followed.
