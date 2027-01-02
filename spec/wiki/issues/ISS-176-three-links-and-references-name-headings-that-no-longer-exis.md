---
id: ISS-176
type: issue
title: Three links and references name headings that no longer exist
status: resolved
created: 2026-12-24
updated: 2027-01-02
sources: []
related: ["[[CON-012-the-readme-is-a-short-overview-and-the-details-live-in-docs]]"]
tags: [issue]
severity: minor
kind: gap
category: other
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2027-01-02
---

# Three links and references name headings that no longer exist

**What's unresolved.** Three references name a heading that was renamed. No check finds this. Should one be added?

**Affects.** `docs/languages.md`, `extractors/AGENTS.md`, `CONTRIBUTING.md`, [[CON-012-the-readme-is-a-short-overview-and-the-details-live-in-docs]].

**Context / evidence.** Found on 2026-12-24 at commit `84049ba`, by comparing each link to a heading in the user docs, the guides and the wiki with the headings of its target.
- `docs/languages.md:131` links to `usage.md#the-release-binary`. The heading is "The release binary and a clone". `docs/agents.md:11` has the right link.
- `extractors/AGENTS.md:10` links to `../AGENTS.md#workflow-spec-first-then-test-driven`. The root guide now has "Choose the workflow" and "Delivery rules".
- `CONTRIBUTING.md:23-24` says: see "Workflow" in `AGENTS.md`. No heading has that name.
- GitHub opens such a link at the top of the page, so a reader does not see that it is broken. `test/checks/wiki_links.py` checks wikilinks only.

**Options.**
1. Correct the three, and let `scripts/check.sh` check the relative Markdown links and their headings in the docs and guides. (Recommended: a renamed heading then fails the check.) The check cannot find a reference in plain text, so the one in `CONTRIBUTING.md` becomes a link.
2. Correct only the three.

**Resolution.** Option 1, decided by the maintainer on 2027-01-02: the two links go to the headings that exist, and `CONTRIBUTING.md` links to the delivery rules. `test/checks/doc_links.py`, part of the step `wiki`, fails on a relative Markdown link to a missing file or heading.
