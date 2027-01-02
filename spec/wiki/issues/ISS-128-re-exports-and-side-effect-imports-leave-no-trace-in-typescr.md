---
id: ISS-128
type: issue
title: Re-exports and side-effect imports leave no trace in TypeScript
status: open
created: 2026-12-24
updated: 2027-01-02
sources: []
related: ["[[BB-009-typescript-extractor]]"]
tags: [issue]
severity: major
kind: question
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Re-exports and side-effect imports leave no trace in TypeScript

**What's unresolved.** Is a re-export a dependency?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. `export * from "../server/auth"`, `export { signIn } from "../server/auth"` and `import "./a"` give no edge. A file `ui/index.ts` that re-exports server code passes `forbid ui -> server`. `export { B as BB }` after an import gives a `uses` edge, without the rename it gives none. [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]] says that imports give no edge and is silent on re-exports.

Tested again on 2027-01-02 at commit `60bcbe6` with TypeScript 6.0.3: `export { signIn } from "../server/auth"` still gives no edge. The severity is major since then, because a forbidden dependency passes the check.

**Options.**
1. Give a `uses` edge for a re-export, and document that side-effect imports give none. (Recommended.)
2. Give no edge for either, make the rename consistent and document it.

**Resolution.** Open.
