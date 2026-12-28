---
id: ISS-199
type: issue
title: Source records of living documents have drifted
status: open
created: 2026-12-28
updated: 2026-12-28
sources: []
related: []
tags: [issue]
severity: major
kind: gap
category: method
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Source records of living documents have drifted

**What's unresolved.** Eight source records cite living documents (files outside `raw/`) whose sha256 no longer matches the record. The files changed after capture, so the wiki pages derived from them may describe an earlier state. Three further records cite URLs that cannot be verified. Should the affected sources be re-captured?

**Affects.** The source records [[SRC-004-guide-for-ai-coding-agents]], [[SRC-005-readme-of-depviewer]], [[SRC-006-contributing-guide]], [[SRC-008-usage-reference]], [[SRC-009-supported-languages]], [[SRC-010-viewer-reference]], [[SRC-034-quick-start-guide]], [[SRC-035-how-depviewer-was-built]] (sha256 mismatch), and [[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]], [[SRC-061-lilienthal-langlebige-softwarearchitekturen-front-matter-and]], [[SRC-062-blog-the-modularity-maturity-index-kmaxat]] (URL, not verifiable). Every wiki page that lists one of these in `sources:` may be stale.

**Context / evidence.** Found on 2026-12-28 by recomputing sha256 for each source record against the file at its `origin:` path. The check `test/checks/wiki_links.py` skips origins outside `raw/` ("a living doc, a URL or a verbal source: drift is for inspect"), so this finding is raised here for the maintainer.

| Record | Origin | Expected sha256 | Actual sha256 |
|---|---|---|---|
| SRC-004 | `../AGENTS.md` | `13de80fb…` | `5e1c3f2b…` |
| SRC-005 | `../README.md` | `be201f84…` | `6b40168f…` |
| SRC-006 | `../CONTRIBUTING.md` | `97ce33e6…` | `5a34e33c…` |
| SRC-008 | `../docs/usage.md` | `a9309fae…` | `08a98546…` |
| SRC-009 | `../docs/languages.md` | `900b515a…` | `c3a38dd2…` |
| SRC-010 | `../docs/viewer.md` | `514274a5…` | `7bbfce24…` |
| SRC-034 | `../docs/quick-start.md` | `3773b8f1…` | `1af78d83…` |
| SRC-035 | `../docs/how-it-was-built.md` | `3dcba6f0…` | `432bac05…` |

URL-based records that cannot be verified: SRC-060, SRC-061, SRC-062.

**Options.**
1. Re-capture the eight drifted sources: read each changed file, update the wiki pages that cite it, and record the new sha256. (Recommended for the documents that changed substantively; a capture run with its opening round.)
2. For each record, decide that the change does not affect what the wiki captured, and update only the sha256 and the `updated:` date. (Faster, but the maintainer must confirm per record that no captured claim changed.)
3. Accept the drift and note on each affected page that its source moved on. (Not recommended: the wiki would keep citing a state it has not read.)

**Resolution.** Open.
