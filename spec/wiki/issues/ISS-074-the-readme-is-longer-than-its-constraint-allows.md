---
id: ISS-074
type: issue
title: The README is longer than its constraint allows
status: resolved
created: 2026-12-23
updated: 2026-12-24
sources: []
related: ["[[CON-012-the-readme-is-a-short-overview-and-the-details-live-in-docs]]"]
tags: [issue]
severity: minor
kind: contradiction
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-24
---

# The README is longer than its constraint allows

**What's unresolved.** The README has outgrown the length its constraint sets. Does the README shrink or does the constraint change?

**Affects.** [[CON-012-the-readme-is-a-short-overview-and-the-details-live-in-docs]].

**Context / evidence.** Read on 2026-12-23 at commit `b8227a4`.
- One side. [[CON-012-the-readme-is-a-short-overview-and-the-details-live-in-docs]] says that the README answers only what depviewer is, why to use it and how to try it, "in about 40 to 60 lines".
- The other side. `README.md` has 83 lines. It also has the sections "Beta" and "Documentation", which the constraint does not name.
- The constraint lists six files in `docs/`. `agent-workflow.md`, `code-review.md`, `drafting.md`, `roadmap.md` and `schemas.md` are missing from its list.

**Options.**
1. Allow about 80 lines, name the two sections, and say "the files in `docs/`" instead of listing them. (Recommended: the README is still an overview, and the list cannot go stale.) The constraint is `accepted`, so the edit sets it back to `review`.
2. Shorten the README to 60 lines, for example by moving the list of documents to a page in `docs/`. Readers then need one more click to find a document.

**Resolution.** The maintainer chose option 1 on 2026-12-24. [[CON-012-the-readme-is-a-short-overview-and-the-details-live-in-docs]] allows about 80 lines and names both sections. It refers to the files in `docs/` instead of listing them.
