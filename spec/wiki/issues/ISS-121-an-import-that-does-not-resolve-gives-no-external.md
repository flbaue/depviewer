---
id: ISS-121
type: issue
title: An import that does not resolve gives no external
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

# An import that does not resolve gives no external

**What's unresolved.** What does the model show for a package without types or without an installation?

**Affects.** [[BB-009-typescript-extractor]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]], [[FR-148-say-how-to-complete-a-scan]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.9.3, the main case twice.

- **Not installed:** `import { signIn } from "axios"` and a call give no edge, and the rule `forbid ui -> ext:axios.**` passes. One error is counted.
- **Without types:** `express` without `@types/express` gives no edge. In JavaScript and without `strict`, no error is counted either.
- **Sibling package that is not built:** no edge, although `docs/languages.md` says that it shows up as an external.

`extractors/typescript/extract.mjs:364-375` returns when a symbol has no declaration. The Go extractor names such an external after the import path. [[FR-148-say-how-to-complete-a-scan]] adds only a hint.

**Options.**
1. Give the external the package name of the import and the imported name. (Recommended.)
2. Keep the behaviour and name the limit in `docs/languages.md`.

**Resolution.** Open.
