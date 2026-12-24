---
id: ISS-139
type: issue
title: Calls through a type assertion count as accesses
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]", "[[ISS-042-parentheses-turn-javascript-and-typescript-calls-into-access]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Calls through a type assertion count as accesses

**What's unresolved.** Which edge kind does a call through `!` or `as` give?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]], [[ISS-042-parentheses-turn-javascript-and-typescript-calls-into-access]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. `svc.run!()` and `(svc.run as F)()` give `access` instead of `call`. [[ISS-042-parentheses-turn-javascript-and-typescript-calls-into-access]] settled the same for parentheses. `accessOf` (`extractors/typescript/extract.mjs:284`) strips only those.

**Options.**
1. Strip assertions and `satisfies` too. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
