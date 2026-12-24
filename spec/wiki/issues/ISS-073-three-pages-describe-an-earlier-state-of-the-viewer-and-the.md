---
id: ISS-073
type: issue
title: Three pages describe an earlier state of the viewer and the roadmap
status: resolved
created: 2026-12-23
updated: 2026-12-24
sources: []
related: ["[[SOL-003-zero-setup-and-small-enough-to-inspect]]"]
tags: [issue]
severity: minor
kind: gap
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-24
---

# Three pages describe an earlier state of the viewer and the roadmap

**What's unresolved.** Three statements about delivered work are out of date. Should they be corrected so that they do not go stale again?

**Affects.** [[SOL-003-zero-setup-and-small-enough-to-inspect]], `docs/roadmap.md`, `docs/how-it-was-built.md`.

**Context / evidence.** Read on 2026-12-23 at commit `b8227a4`.
- [[SOL-003-zero-setup-and-small-enough-to-inspect]] says "the viewer template is five parts in `viewer/`". The folder holds 15 parts.
- `docs/roadmap.md`, section "Shipped", says that the 82 requirements of the releases up to m6 are those "with `delivery: implemented` or `outdated`". 96 requirements have one of these values, because the 14 of [[RDM-019-m12-viewer-redesign]] are delivered and not released yet.
- `docs/how-it-was-built.md` says that the viewer's interactive parts "are tested by hand rather than by automated UI tests". [[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]] requires a UI scenario for each delivered viewer requirement, and `test/ui/` holds them.

**Options.**
1. Correct all three without numbers that change: "is split into parts", "the requirements of the releases below", and a sentence that names the UI scenarios and what is still tried by hand. (Recommended: no later delivery makes them wrong again.) [[SOL-003-zero-setup-and-small-enough-to-inspect]] is `accepted`, so the edit sets it back to `review`.
2. Update only the numbers. The next viewer part or delivery makes them wrong again.

**Resolution.** The maintainer chose option 1 on 2026-12-24. [[SOL-003-zero-setup-and-small-enough-to-inspect]] and `docs/roadmap.md` name no number any more, and `docs/how-it-was-built.md` names the UI scenarios.
