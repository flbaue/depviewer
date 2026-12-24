---
id: ISS-129
type: issue
title: Vue and Svelte files are left out without a note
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

# Vue and Svelte files are left out without a note

**What's unresolved.** How does a scan tell that it left out component files?

**Affects.** [[BB-009-typescript-extractor]], [[FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler]], [[FR-148-say-how-to-complete-a-scan]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3. `App.vue` imports and calls `f`, and `main.ts` imports `App.vue`. The component is not in the model, its use of `f` is lost, and the import counts as an error. No note and no documentation says so. The same filter leaves out Svelte and Astro files, which the review did not run.

**Options.**
1. Print a note with the number of such files, and name the limit in `docs/languages.md`. (Recommended.)
2. Read the script blocks with the compilers of these frameworks. This needs new dependencies ([[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]).

**Resolution.** Open.
