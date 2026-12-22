---
id: SRC-063
type: source
title: "Research doc: Modularity Maturity Index, how it works in practice"
status: ingested
created: 2026-12-14
updated: 2026-12-14
tags: [source]
source-type: document
origin: "https://claude.ai/artifact/WdKWPjqQYA7U1BdtxXx432"
captured: "2026-12-14"
sha256:
ingested-pages: ["[[FR-122-evaluate-with-the-modularity-maturity-index]]", "[[ISS-027-check-the-mmi-table-of-fr-122-against-lilienthal-s-book]]"]
---

# Research doc: Modularity Maturity Index, how it works in practice

The maintainer's own research doc, a private claude.ai artifact read at revision 7 (2026-12-14). It has no file to hash. It summarises the MMI from public sources: the category weights 45, 30 and 25 percent and the hierarchy split 15 and 15 percent from Lilienthal's GSAS 2022 talk (Apiumhub's summary), the modularity split and criterion names from the mmi-analyzer article, the assessment as a target-versus-actual analysis with a reviewer and a live workshop, and its limits. It names chapter 11 of the 4th edition of *Langlebige Software-Architekturen* (2024) and chapter 4 of *Software Architecture Metrics* (O'Reilly, 2022) as holding the full calculation, read only as previews. It describes criteria 2.2 as the share of code in cycles.

## Closing round
1. Criteria 2.2.1 and 2.2.2 count types and packages in cycles (the skill) or the share of code in cycles (this doc)? → Keep types and packages, as the skill's thresholds were set for them, and note the difference (recommended option).
2. How is the table checked against the book before FR-122 is built? → The maintainer has the book at home and will provide the details later.
