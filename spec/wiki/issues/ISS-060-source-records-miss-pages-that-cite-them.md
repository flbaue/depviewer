---
id: ISS-060
type: issue
title: Source records miss pages that cite them
status: resolved
created: 2026-12-22
updated: 2026-12-28
sources: []
related: ["[[ISS-200-six-issue-pages-have-no-inbound-links]]"]
tags: [issue]
severity: minor
kind: gap
category: other
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Source records miss pages that cite them

**What's unresolved.** 28 times a page lists a source in `sources:` while that source's `ingested-pages:` does not list the page. The metamodel declares the two fields as inverses. Readers of a source record miss what rests on it.

**Affects.**
- [[SRC-001-vision-and-goal-of-depviewer]]: [[RDM-017-m11-structure-over-time]]
- [[SRC-050-chat-strategic-product-review]]: [[BB-015-mcp-server]], [[FR-077-explain-each-command-in-its-help]], [[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]], [[RDM-002-m6-easy-start]], [[RDM-003-m7-more-languages]], [[RDM-004-m8-explore-and-share]], [[RDM-005-m9-build-and-speed]], [[RDM-015-m9-scan-speed-and-the-cache]]
- [[SRC-052-chat-a-safe-scan-by-default-and-a-trusted-build-on-request]]: [[DT-025-trusted-project]]
- [[SRC-056-chat-go-support]]: [[CON-003-no-network-access-during-a-scan]], [[CON-008-depviewer-is-open-source-under-the-agpl]], [[CON-010-extractors-pin-their-dependencies]], [[DN-001-developer-machine]], [[DN-006-ci-runner]], [[EIF-006-package-registries]], [[FR-105-run-the-projects-build-only-when-trusted]], [[ISS-021-go-support-is-missing-from-the-deployment-licence-and-networ]], [[QR-009-a-project-scans-with-the-depviewer-binary-and-its-own-toolchain]]
- [[SRC-057-chat-query-and-check-output-an-agent-can-read-at-a-glance]]: [[RDM-016-m10-answers-at-a-glance]]
- [[SRC-058-findings-from-scanning-depviewer-with-itself]]: [[FR-131-keep-classes-with-the-same-name-in-different-source-sets]], [[ISS-023-renaming-a-plain-source-root-s-module-without-a-migration-br]], [[ISS-029-source-sets-that-declare-one-class-share-one-node]], [[RDM-014-m6-mixed-repositories]]
- [[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]: [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]], [[ISS-027-check-the-mmi-table-of-fr-122-against-lilienthal-s-book]]
- [[SRC-061-lilienthal-langlebige-softwarearchitekturen-front-matter-and]]: [[ISS-027-check-the-mmi-table-of-fr-122-against-lilienthal-s-book]]
- [[SRC-063-research-doc-modularity-maturity-index-how-it-works-in-pract]]: [[ISS-027-check-the-mmi-table-of-fr-122-against-lilienthal-s-book]]

**Context / evidence.** Found by the inspect of 2026-12-22, by comparing both fields on every page. Capture writes `ingested-pages:`. Most of these pages got the source later. The inspect skill does not let Inspect repair this field, and `scripts/check.sh wiki` does not check it.

**Options.**
1. Add the missing pages to the source records once, and add the pair to `test/checks/wiki_links.py` so that it stays complete (recommended).
2. Read `ingested-pages:` as "touched by the capture" only. Then the later additions are correct, and the metamodel's inverse is wrong, which is for the method's repository to change.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. The 28 entries are added, and `test/checks/wiki_links.py` fails on a missing one.
