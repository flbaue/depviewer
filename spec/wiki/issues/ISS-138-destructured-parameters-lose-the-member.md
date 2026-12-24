---
id: ISS-138
type: issue
title: Destructured parameters lose the member
status: open
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]", "[[ISS-041-bracket-calls-and-destructuring-lose-method-dependencies]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Destructured parameters lose the member

**What's unresolved.** Does a member taken from a destructured parameter count?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]], [[ISS-041-bracket-calls-and-destructuring-lose-method-dependencies]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. `function par({ run }: A) { run(); }` gives only `uses` to `A`. For a constant, [[ISS-041-bracket-calls-and-destructuring-lose-method-dependencies]] settled that the member counts.

**Options.**
1. Treat a parameter like a constant. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
