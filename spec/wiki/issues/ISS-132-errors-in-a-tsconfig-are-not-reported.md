---
id: ISS-132
type: issue
title: Errors in a tsconfig are not reported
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

# Errors in a tsconfig are not reported

**What's unresolved.** What should a scan say about a config it cannot read in full?

**Affects.** [[BB-009-typescript-extractor]], [[FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler]], [[FR-119-count-errors-per-language-and-mark-incomplete-languages]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3.

- With one stray token in `tsconfig.json`, `paths` is lost and so is every edge through an alias. No message names the config.
- With `extends` of a package that is not installed, the inherited options are missing. The scan reports 0 errors and no note.

The code is in `extractors/typescript/extract.mjs:84-85`.

**Options.**
1. Use the options TypeScript could read, print its diagnostics and count them. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
