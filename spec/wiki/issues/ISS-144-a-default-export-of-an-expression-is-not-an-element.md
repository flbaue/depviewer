---
id: ISS-144
type: issue
title: A default export of an expression is not an element
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# A default export of an expression is not an element

**What's unresolved.** Should `export default () => ...` be an element?

**Affects.** [[BB-009-typescript-extractor]], [[FR-063-map-typescript-and-javascript-declarations-to-model-elements]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. `export default () => f()` gives no element. The call of `f` and the callers of the export count for the file.

**Options.**
1. Add a function element named `default`. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
