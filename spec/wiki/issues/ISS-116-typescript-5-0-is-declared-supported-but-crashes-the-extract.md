---
id: ISS-116
type: issue
title: TypeScript 5.0 is declared supported but crashes the extractor
status: resolved
created: 2026-12-24
updated: 2026-12-24
sources: []
related: ["[[BB-009-typescript-extractor]]", "[[QR-017-every-supported-toolchain-version-is-tested]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-24
---

# TypeScript 5.0 is declared supported but crashes the extractor

**What's unresolved.** Which is the oldest supported TypeScript version?

**Affects.** [[BB-009-typescript-extractor]], [[FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler]], [[FR-010-choose-the-toolchain-in-a-fixed-order]].

**Context / evidence.** Tested on 2026-12-24 at commit `527586f` with TypeScript 5.0.4, the main case twice. With TypeScript 5.0.4 and one unresolved name in a `.js` file, the extractor ends with `TypeError: ts.isJsxNamespacedName is not a function`. The scan skips the language and exits 0. The range in `extractors/typescript/extract.mjs:23` starts at 5.0.0. The call is in `extractors/typescript/extract.mjs:315`. 5.1.6 and later work.

**Options.**
1. Call the function only when it exists, and run the fixture with the oldest supported version in CI. (Recommended.)
2. Raise the minimum to 5.1. Projects on 5.0 then use the next candidate, such as the pinned copy. Once [[FR-161-use-only-the-project-s-typescript]] removes that copy, they are skipped.

**Resolution.** Option 1, decided by the maintainer on 2026-12-24. The extractor calls the function only when it exists. The oldest supported version is 5.0.2, the first release of the 5.0 line. The `ts` step of `scripts/check.sh` scans the TypeScript fixtures and a project with undeclared names with it, also in CI.
