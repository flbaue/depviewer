---
id: ISS-027
type: issue
title: Check the MMI table of FR-122 against Lilienthal's book
status: open
created: 2026-12-21
updated: 2026-12-21
sources: ["[[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]", "[[SRC-061-lilienthal-langlebige-softwarearchitekturen-front-matter-and]]", "[[SRC-063-research-doc-modularity-maturity-index-how-it-works-in-pract]]"]
related: ["[[FR-122-evaluate-with-the-modularity-maturity-index]]", "[[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]]"]
tags: [issue]
severity: major
kind: gap
category: requirements
raised-by: "[[STK-004-maintainer]]"
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Check the MMI table of FR-122 against Lilienthal's book

**What's unresolved.** The criteria, thresholds and weights of the Modularity Maturity Index in [[FR-122-evaluate-with-the-modularity-maturity-index]] come from a third-party skill. Only the category weights and the split of hierarchy are confirmed, by a summary of her GSAS 2022 talk. The split of modularity, every threshold, the sizes behind 1.3 (300, 50, 30 and 10) and whether 2.2 counts types and packages or lines are not.

**Affects.** [[FR-122-evaluate-with-the-modularity-maturity-index]], its acceptance criteria and fixture numbers, [[FR-123-evaluate-the-architecture-with-an-evaluation-model]], whose criteria use them, and [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]], whose panel shows them.

**Context / evidence.** The skill's table ([[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]). The book excerpt gives the scale, the ranges and the principles, but no table ([[SRC-061-lilienthal-langlebige-softwarearchitekturen-front-matter-and]]). The maintainer's research doc names chapter 11 of the 4th edition of *Langlebige Software-Architekturen* (2024) and chapter 4 of *Software Architecture Metrics* (O'Reilly, 2022) as holding the full calculation, and describes 2.2 as a share of code ([[SRC-063-research-doc-modularity-maturity-index-how-it-works-in-pract]]). The maintainer can read the book in a few weeks.

**Options.**
1. The book matches the skill: remove the assumption marker from FR-122.
2. The book differs: align FR-122's criteria, thresholds and fixture numbers with the book, and record it as a source.

**Resolution.** Open. FR-122 is not built before this is resolved.
