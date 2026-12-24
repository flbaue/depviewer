---
id: ISS-043
type: issue
title: JavaScript can report zero errors for an unresolved call
status: resolved
created: 2026-12-22
updated: 2026-12-24
sources: []
related: ["[[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]]", "[[ISS-046-how-should-extractor-tests-compare-equivalent-source-forms]]", "[[ISS-142-a-nocheck-comment-hides-unresolved-names-in-typescript]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# JavaScript can report zero errors for an unresolved call

**What's unresolved.** How should the extractor count unresolved names when JavaScript type checking is off?

**Affects.** [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** [Reviewed extractors/typescript/extract.mjs](https://github.com/flbaue/depviewer/blob/b5063298a0e98c45abd997dee37e7f7e7e9110e5/extractors/typescript/extract.mjs#L356-L370). Scan a JavaScript file containing `export function broken() { return missingFunction() }` without a declaration for missingFunction. TypeScript 5.9.3 produced no target and zero errors. The extractor forces `checkJs` off and [skips missing symbols](https://github.com/flbaue/depviewer/blob/b506329/extractors/typescript/extract.mjs#L321-L330). The requirement says unresolved names count as errors.

**Options.**
1. Count unresolved references independently of diagnostics and avoid counting the same error twice. Test declared globals and both checkJs settings.
2. Respect the project setting and disclose when diagnostics omit unresolved names. This requires a narrower reporting guarantee.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]] states it. The step `ts` of `scripts/check.sh` tests a file with and without `// @ts-check`. Names of the runtime count too when nothing declares them, such as `process` without `@types/node`, as they do in TypeScript. Not counted: an import of a missing module in such a file, and a missing member, because JavaScript can add members at run time.
