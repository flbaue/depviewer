---
id: ISS-184
type: issue
title: Two pages do not mention the gaps of a scan
status: resolved
created: 2026-12-25
updated: 2027-01-02
sources: []
related: ["[[RS-002-check-a-change-in-ci-against-the-baseline]]"]
tags: [issue]
severity: minor
kind: gap
category: other
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# Two pages do not mention the gaps of a scan

**What's unresolved.** `docs/usage.md` and [[RS-002-check-a-change-in-ci-against-the-baseline]] leave out what the reports say about skipped code. Should both be completed?

**Affects.** `docs/usage.md`, [[RS-002-check-a-change-in-ci-against-the-baseline]].

**Context / evidence.** Read on 2026-12-25 at commit `053c293`.

- `docs/usage.md`, section "Querying dependencies", lists the fields of `query --format json` without `gaps`. [[FR-148-say-how-to-complete-a-scan]] added the field, [[FR-045-query-dependents-dependencies-paths-and-cycles]] and `docs/incomplete-results.md` name it, and `schema/query-report.schema.json` describes it.
- [[RS-002-check-a-change-in-ci-against-the-baseline]] gives one reason for exit code 2: "An invalid file or model gives exit code 2 before any rule runs." Since [[FR-145-report-the-gaps-of-a-scan-in-check]], `check` also exits 2 after it wrote the full report, when the scan skipped code.

**Options.**
1. Add `gaps` to the list in `docs/usage.md` and the second reason to the notes of [[RS-002-check-a-change-in-ci-against-the-baseline]]. (Recommended: both are one sentence.)
2. Correct only `docs/usage.md`, which users read.

**Resolution.** Option 1, decided by the maintainer on 2027-01-02: `docs/usage.md` lists `gaps`, and the notes of [[RS-002-check-a-change-in-ci-against-the-baseline]] give the second reason for exit code 2. That page is back in `review`.
