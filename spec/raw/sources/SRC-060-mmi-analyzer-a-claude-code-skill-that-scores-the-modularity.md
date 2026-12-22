---
id: SRC-060
type: source
title: "mmi-analyzer: a Claude Code skill that scores the Modularity Maturity Index"
status: ingested
created: 2026-12-14
updated: 2026-12-14
tags: [source]
source-type: document
origin: "https://github.com/wfukatsu/claude-skills/blob/a473c961733640533439915b4d623fa48eede7af/skills/mmi-analyzer/references/mmi_scoring_table.md"
captured: "2026-12-14"
sha256: 702bee101afbb58a0c76849062b3e54dad4d3ee9da786842843c15e7c23601eb
ingested-pages: ["[[FR-122-evaluate-with-the-modularity-maturity-index]]", "[[FR-123-evaluate-the-architecture-with-an-evaluation-model]]", "[[FR-130-record-the-cyclomatic-complexity-of-methods]]", "[[FR-059-diff-two-scans-or-branches]]", "[[FR-120-allow-small-cycles-and-flag-new-dependencies-between-groups]]", "[[FR-129-evaluate-change-coupling-and-hotspots-from-the-git-history]]", "[[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]]", "[[ISS-027-check-the-mmi-table-of-fr-122-against-lilienthal-s-book]]"]
---

# mmi-analyzer: a Claude Code skill that scores the Modularity Maturity Index

A Claude Code skill for Python projects by wfukatsu, read at commit `a473c96` of [claude-skills](https://github.com/wfukatsu/claude-skills/tree/a473c961733640533439915b4d623fa48eede7af/skills/mmi-analyzer), with its article [Measuring Modularity Maturity Index (MMI) with Claude Code](https://zenn.dev/wfukatsu/articles/467a817fafce6e) (2026-02-10). It scores the MMI from 0 to 10 with 22 criteria in six sub-categories, weighted 25, 10, 10, 15, 15 and 25 percent, and threshold tables it says follow Carola Lilienthal's table. Five criteria take a reviewer's 0, 5 or 10. The sha256 is that of `references/mmi_scoring_table.md`. The repository has no license: the thresholds and weights are taken from it as data with attribution, no text or code is copied, and its scripts approximate several criteria by file and class names.

## Closing round
1. Does the fresh review's finding on pairs of a nested type and the type around it go with the existing rule that they make no cycle? → Yes: a pair where one element contains the other does not count, as the agent proposed with "fix all as recommended".
2. Where do lines per type and per method and the cyclomatic complexity come from? → A requirement of their own, [[FR-130-record-the-cyclomatic-complexity-of-methods]], unscheduled. Until it is built, criteria 1.3.1, 1.3.2 and 1.3.4 have no value and are left out, as the agent proposed. Superseded by item 3: the premise was wrong.
3. A follow-up review found that the model already has the lines of every type and member, so 1.3.1 and 1.3.2 can be measured now. What does FR-130 become? → The cyclomatic complexity only, on m11, so the MMI is complete when m11 ships.
4. What does `evaluate mmi` do when a sub-category has no criterion with a value? → No MMI, and it names the sub-category (recommended option).
5. A violation share on a role view without rules? → No value (recommended option).
6. FR-122 holds the skill's thresholds, while this record said nothing is copied. → Keep the table and cite it, as data with attribution (recommended option).

## Decisions in the opening round
- The maintainer shared the skill and asked how FR-122 should use its table. → Adopt the full table: all 22 criteria with their definitions, the ones the scan cannot measure yet named (recommended option).
- Values or scores? → Values and scores: each criterion its value and its score from 0 to 10, plus the weighted MMI. Judgment criteria come from a reviewer file and default to 5. This supersedes item 37 of [[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]].
- How does `evaluate mmi` know the role of a view? → A `role` on the view in the architecture file: `domain` or `layers`, and `patterns` for the pattern criteria (recommended option).
- The 14 findings of the scoped review of the evaluation models? → Fix all as recommended.
