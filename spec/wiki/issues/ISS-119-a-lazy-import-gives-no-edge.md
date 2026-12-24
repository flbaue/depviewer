---
id: ISS-119
type: issue
title: A lazy import gives no edge
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]"]
tags: [issue]
severity: major
kind: ambiguity
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A lazy import gives no edge

**What's unresolved.** Is `import("./x")` a dependency on the file?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3, the main case twice. `export const Page = lazy(() => import("../server/auth"))` gives no edge, and the rule `forbid ui -> server` passes with 0 errors. `typeof import("./a")` is lost too. `import("./a").then(m => m.over())` works through the member. [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]] says that imports give no edge and does not mention dynamic ones. The extractor visits only identifiers (`extractors/typescript/extract.mjs:349-355`).

**Options.**
1. Give a `uses` edge to the file for `import()`, for `require()` without a member and for import types. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
