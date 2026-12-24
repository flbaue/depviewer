---
id: ISS-118
type: issue
title: Exported destructured constants lose their file
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]", "[[ISS-041-bracket-calls-and-destructuring-lose-method-dependencies]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Exported destructured constants lose their file

**What's unresolved.** Where does a reference to a destructured constant point when its member is no declaration of the project?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]], [[ISS-041-bracket-calls-and-destructuring-lose-method-dependencies]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3, the main case twice. `server/auth.ts` has `export const { useA } = mk("A")`, where `mk` returns a `Record`. A call of `useA()` in `ui/btn.ts` gives no edge. With an object typed by a package, such as `export const { signIn } = NextAuth()`, the edge goes only to the package. A rule `forbid ui -> server` passes with 0 errors. The review used stand-ins, not NextAuth itself. `destructuredMember`, the fix of [[ISS-041-bracket-calls-and-destructuring-lose-method-dependencies]], replaces the declaration even when the member has none in the project (`extractors/typescript/extract.mjs:296-305` and `extractors/typescript/extract.mjs:367-374`).

**Options.**
1. Follow the member only when the project declares it. Otherwise link to the constant, and give each top-level constant of a pattern its own element. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
