---
id: ISS-200
type: issue
title: Six issue pages have no inbound links
status: open
created: 2026-12-28
updated: 2026-12-28
sources: []
related: ["[[ISS-060-source-records-miss-pages-that-cite-them]]", "[[ISS-061-the-viewer-s-escaping-of-names-has-no-test]]", "[[ISS-178-the-causes-of-an-incomplete-scan-have-no-count-and-no-exampl]]", "[[ISS-179-the-option-require-complete-accepts-no-expected-causes]]", "[[ISS-180-the-reports-do-not-name-compiled-classes-that-were-too-old-t]]", "[[ISS-181-a-file-name-that-is-not-ascii-ends-the-scan-without-a-utf-8]]"]
tags: [issue]
severity: minor
kind: gap
category: other
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Six issue pages have no inbound links

**What's unresolved.** Six issue pages are listed in the index but no content page links to them. Readers navigating the wiki graph cannot reach them except through the index. Should a page link to each, or should the resolved ones be left as they are?

**Affects.** [[ISS-060-source-records-miss-pages-that-cite-them]] (resolved), [[ISS-061-the-viewer-s-escaping-of-names-has-no-test]] (resolved), [[ISS-178-the-causes-of-an-incomplete-scan-have-no-count-and-no-exampl]] (open), [[ISS-179-the-option-require-complete-accepts-no-expected-causes]] (resolved), [[ISS-180-the-reports-do-not-name-compiled-classes-that-were-too-old-t]] (open), [[ISS-181-a-file-name-that-is-not-ascii-ends-the-scan-without-a-utf-8]] (open).

**Context / evidence.** Found on 2026-12-28 by checking every wiki page for inbound wikilinks. Each of the six is linked only from `_system/index.md`; no page in `wiki/` outside `wiki/issues/` references them. The three open issues (ISS-178, ISS-180, ISS-181) describe scan and report gaps that the requirements for scanning and reporting might be expected to link to.

**Options.**
1. Add a `related:` link from each affected requirement or building block to the open issues (ISS-178, ISS-180, ISS-181), and leave the resolved ones linked only from the index. (Recommended: the open issues describe gaps in delivered behaviour, and the requirement pages are the natural place to discover them.)
2. Link all six from a relevant page, resolved or not, so the graph reaches every issue.
3. Accept that issues are reachable through the index alone and close this finding.

**Resolution.** Open.
