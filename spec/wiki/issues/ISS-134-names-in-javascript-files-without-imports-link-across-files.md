---
id: ISS-134
type: issue
title: Names in JavaScript files without imports link across files
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Names in JavaScript files without imports link across files

**What's unresolved.** Which declaration does a name mean in a file that TypeScript reads as a global script?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]], [[QR-004-no-dependency-is-invented]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3, the main case twice. `b.js` and `c.js` both declare `function init()`, and neither has an import or export. A call of `init()` in `c.js` links to `b.js`. TypeScript merges the global names of such files, and `extractors/typescript/extract.mjs:368` takes the first declaration.

**Options.**
1. Prefer a declaration in the same file. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
