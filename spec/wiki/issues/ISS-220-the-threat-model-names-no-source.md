---
id: ISS-220
type: issue
title: The threat model names no source
status: resolved
created: 2026-12-31
updated: 2027-01-02
sources: []
related: ["[[CC-010-threat-model]]"]
tags: [issue]
severity: minor
kind: gap
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# The threat model names no source

**What's unresolved.** [[CC-010-threat-model]] has an empty `sources:` and no `> [!assumption]`. It is the only page outside the Issues with neither. Where do its claims and its accepted risks come from?

**Affects.** [[CC-010-threat-model]].

**Context / evidence.** Read on 2026-12-31 at commit `69bfdc5`. `spec/AGENTS.md` asks for a source in `sources:`, or an Issue or a flag for a claim without one.

- An agent's security review wrote the page on 2026-12-28 ([PR 170](https://github.com/flbaue/depviewer/pull/170)). No record in `raw/sources/` covers that review.
- Three risks are listed as accepted since 2026-12-29: [[ISS-209-edit-server-session-key-travels-in-the-url]], [[ISS-213-check-workflow-executes-pr-controlled-code]] and [[ISS-215-release-build-downloads-kotlin-compilers-supply-chain]]. Only [PR 172](https://github.com/flbaue/depviewer/pull/172) says that the maintainer decided them. The Issues say "decided" without a name.

**Options.**
1. Add a source record for the review and the maintainer's decisions, and cite it in `sources:`. (Recommended: who accepted a security risk should be readable in the wiki.)
2. Mark the page's claims as `> [!assumption]` until the maintainer has read them. The page is still a `draft`.

**Resolution.** Option 1, decided by the maintainer on 2027-01-02: [[SRC-080-security-review-of-2026-12-28-and-the-maintainer-s-decisions]] records the review and the decisions, and [[CC-010-threat-model]] cites it.
