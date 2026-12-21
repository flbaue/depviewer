---
id: SRC-059
type: source
title: "Chat: roadmap by topic and a tag per release"
status: ingested
created: 2026-12-14
updated: 2026-12-21
tags: [source]
source-type: transcript
origin: "raw/ingested/2026-12-14-chat-roadmap-by-topic-and-a-tag-per-release.md"
captured: "2026-12-14"
sha256: 29f283158ad6efa984cb4e92bcb0c275ff521761e848a1146579076f88f270c8
ingested-pages: ["[[RDM-002-m6-easy-start]]", "[[RDM-003-m7-more-languages]]", "[[RDM-004-m8-explore-and-share]]", "[[RDM-005-m9-build-and-speed]]", "[[RDM-006-shipped-scanning]]", "[[RDM-007-shipped-languages]]", "[[RDM-008-shipped-explore-the-structure]]", "[[RDM-009-shipped-views-and-the-architecture-file]]", "[[RDM-010-shipped-rules-and-check]]", "[[RDM-011-shipped-agent-interface]]", "[[RDM-012-shipped-code-review]]", "[[RDM-013-shipped-one-go-binary]]", "[[RDM-014-m6-mixed-repositories]]", "[[RDM-015-m9-scan-speed-and-the-cache]]", "[[RDM-016-m10-answers-at-a-glance]]", "[[RDM-017-m11-structure-over-time]]", "[[FR-057-measure-and-compare-structure-over-time]]", "[[FR-058-compute-structure-metrics-and-trends]]", "[[FR-059-diff-two-scans-or-branches]]", "[[FR-120-allow-small-cycles-and-flag-new-dependencies-between-groups]]", "[[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]]", "[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]", "[[GOAL-003-ai-agents-check-and-explain-their-own-changes]]", "[[GOAL-004-one-answer-in-every-interface]]", "[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]", "[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]", "[[FR-122-evaluate-with-the-modularity-maturity-index]]", "[[FR-123-evaluate-the-architecture-with-an-evaluation-model]]", "[[FR-124-evaluate-with-the-package-metrics-of-robert-c-martin]]", "[[FR-125-evaluate-with-the-levelization-metrics-of-john-lakos]]", "[[FR-126-evaluate-with-the-component-measures-of-the-sig-maintainabil]]", "[[FR-127-evaluate-with-propagation-cost-and-core-size]]", "[[FR-128-evaluate-with-the-decoupling-level]]", "[[FR-129-evaluate-change-coupling-and-hotspots-from-the-git-history]]", "[[FR-130-record-the-cyclomatic-complexity-of-methods]]"]
---

# Chat: roadmap by topic and a tag per release

The maintainer's requests of 2026-12-13 and 2026-12-14, with later rounds up to 2026-12-21, to put every requirement on a release grouped by topic and to end each release with a tag, and the answers to the open points, among them the clarified FR-058 and FR-059.

## Closing round
1. How does the viewer get the earlier model for the change of the metrics ([[FR-058-compute-structure-metrics-and-trends]]) and the added and removed arcs ([[FR-059-diff-two-scans-or-branches]])? → A scan with `--before <model>` writes them into the viewer, so the core computes them once (recommended option).
2. May [[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]] close, with the goals' horizons naming the delivering tag (`v0.1.0` for GOAL-002, GOAL-004 and GOAL-005, `v0.2.0` for GOAL-003) and the entries citing this source? → Yes. The four goals go back to `review` (recommended option).
3. Should `check` get rules on the metrics? → Yes, a new requirement, [[FR-120-allow-small-cycles-and-flag-new-dependencies-between-groups]] (not the recommended option, which was not now).
4. Which metric rule kinds? → The maintainer asked for advice. The agent advised against a fixed limit on instability, since the right number is hard to pick and `layers` and `allow-only` already guard the direction, and for a limit on the size of a cycle and a ratchet with `check --before`. The maintainer chose `max-cycle-size` and the ratchet (recommended option). Superseded by item 22: `max-cycle-size` became `max` on `no-cycles`.
5. What does a metric rule measure? → The groups of the rule's view, as the other rules do (recommended option).
6. Which release gets the metric rules? → m11, with the metrics, tag `v0.10.0` (recommended option).
7. The maintainer asked which metrics Carola Lilienthal recommends for long-lived architectures. The agent named her Modularity Maturity Index (modularity, hierarchy, pattern consistency), and from it the share of elements in cycles, the share of violating dependencies and the size balance. Which of them does [[FR-058-compute-structure-metrics-and-trends]] add? → All three.
8. Do external packages count in Ce ([[FR-058-compute-structure-metrics-and-trends]])? → No, only the project's own modules and packages (recommended option).
9. How is a `no-growth` violation of a group's coupling reported ([[FR-120-allow-small-cycles-and-flag-new-dependencies-between-groups]])? → One violation per new pair of innermost groups, placed at its references, fingerprinted by view, rule and the two groups (recommended option).
10. The remaining details, settled as the agent proposed (recommended option): `max-cycle-size` checks ungrouped code and takes `within` like `no-cycles`. Rules leave test code out by default, `metrics` counts it unless `--no-tests`. `query allowed` answers for both rules. The viewer draws a removed dependency only when both its elements still exist and lists the others in a panel ([[FR-059-diff-two-scans-or-branches]]). Superseded by items 22 and 27: `max` on `no-cycles`, and `metrics` leaves test code out unless `--tests`.
11. Can a baseline accept a `no-growth` violation ([[FR-120-allow-small-cycles-and-flag-new-dependencies-between-groups]])? → Yes, `check --update-baseline` takes `--before`, and a run without it does not count them as resolved (recommended option). Superseded by item 45: `no-growth` has no baseline entries.
12. What does `query allowed` answer under `no-growth`? → "Not allowed" when the dependency joins two groups with no dependency yet in the current model (recommended option).
13. Do `metrics` and `diff` get MCP tools? → Yes, both (recommended option). Superseded by item 20 for `metrics`: its MCP tool moved to [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]].
14. Where do the cycle share, the violation share and the size balance show? → On the command line only (recommended option). Superseded by item 20: the size balance moved to [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]].
15. The command shape `depviewer metrics [<project-dir>]` with `--model`, `--rules`, `--before`, `--no-tests` and `--format json`? → Yes (recommended option). Superseded by item 27: `--tests` replaces `--no-tests`.
16. Size balance as the largest over the median, per level, in the lines of an element's own files? → Yes (recommended option). Superseded by item 20: the size balance moved to [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]].
17. `no-growth` defaults to `level: package`? → Yes (recommended option). Superseded by item 23: `no-growth` lost its cycle half and its level.
18. Is "in older code `no-cycles` reports every small cycle, so teams turn it off" the maintainer's experience? → "Never heard of that". The sentence is dropped.
19. An instability of 0 without dependencies, a package cycle share over the packages that hold files, and a violation share per view that counts each named dependency once against all dependencies from the project's code? → Yes, all three (recommended option). Superseded by item 44 for the violation share.
20. A fresh design review of FR-057 to FR-120 found factual errors, the violation share distorted by cycles, coupling and size measured on packages instead of the architecture's modules, a cycle ratchet weaker than `no-cycles` with a baseline, and a scope too large for one release. Shrink m11 to the smaller version? → Yes (recommended option). Size balance, the metric columns for every row, the removed-dependency panel and the MCP `metrics` tool move to a new draft requirement on no release, [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]] (recommended option).
21. On what does `metrics` measure coupling? → The groups of a view and the modules, with the number of dependencies between groups. Packages are left out (recommended option).
22. Merge `max-cycle-size` into `no-cycles`? → Yes, `no-cycles` takes `max` (recommended option).
23. What becomes of `no-growth`? → Only its pairs of groups, `warning` by default. Its cycle half goes, `no-cycles` with a baseline covers it (recommended option).
24. Should `diff` aggregate? → Yes, `--level` with counts, default `package`, `group` with `--rules` (recommended option).
25. Violations in `diff`? → Yes, with `--rules`, compared by the baseline's fingerprints (recommended option).
26. How does CI get the earlier model? → The GitHub Action takes a `before` input, `docs/code-review.md` shows how to keep the model of `main`, and depviewer warns when the two models come from other tools or extractor versions (recommended option).
27. Test code in `metrics`? → Left out unless `--tests`, as the rules leave it out. The viewer's numbers follow its Tests toggle (recommended option).
28. Exit codes of `metrics` and `diff`? → 0, or 2 on misuse (recommended option).
29. Instability when Ca and Ce are both 0? → "–", `null` in JSON (recommended option). This replaces item 19's 0.
30. What does the viewer show after a user edits a view? → The scan's values for the architecture file's views. An edited or new view shows no coupling and a note to rescan (recommended option). Superseded by item 43: the viewer computes the values from the current grouping.
31. Which view without `--view`? → Every view, as `check` does, and the architecture file is found as `check` finds it (recommended option).
32. References or dependencies in the coupling strength and the diff counts? → References, as FR-113 counts them (recommended option).
33. Does `check --update-baseline` without `--before` keep the `no-growth` entries? → Yes, as it keeps the entries of views left out with `--view` (recommended option). Superseded by item 45: `no-growth` has no baseline entries.
34. The maintainer asked for draft requirements for the metrics of Carola Lilienthal. Which of her remaining measures? → An MMI-style summary only, not code in modules, size balance or module interfaces as requirements of their own.
35. Where does it go? → A new release m12 after m11, planned tag `v0.11.0` (recommended option), under [[FR-057-measure-and-compare-structure-over-time]] (recommended option). Superseded by item 42 for the release.
36. Which criteria does the summary gather? → All four: cycles, violation share, code in modules and size balance. The size balance therefore moves from [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]] to [[FR-122-evaluate-with-the-modularity-maturity-index]].
37. Scores or values? → Values only, as her weights and thresholds could not be checked (recommended option). Superseded by [[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]: values and scores.
38. How is it reached? → `metrics --summary` (recommended option). Superseded by item 41.
39. The maintainer asked whether other sources have similar systems of metrics, and chose to offer evaluation models instead of single metrics. Which models get draft requirements? → All of them in the end, MMI first. Using the Git history is reasonable where it fits, so change coupling and hotspots are one of them.
40. How do the models relate to [[FR-058-compute-structure-metrics-and-trends]]? → The models replace it. FR-058 is deprecated.
41. How is a model called? → `depviewer evaluate <name>` (recommended option). This supersedes item 38.
42. What goes on a release? → The framework and MMI (recommended option), on m11 rather than a release of their own. This supersedes item 35: m12 is removed and RDM-018 retired.
43. A fresh review of the metric requirements followed. Where do the coupling per group and its viewer display go? → Into the Martin model, counted on types as Martin counts them, and the viewer display into [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]] (recommended option).
44. What does the violation share count? → Pairs of types, external types included, so every rule kind counts (recommended option). This supersedes item 19's count of dependencies.
45. How does [[FR-120-allow-small-cycles-and-flag-new-dependencies-between-groups]] handle stale `no-growth` baseline entries and shrinking cycles? → Both fixes (recommended option): `no-growth` gets an `allow` list instead of the baseline, and a cycle inside a baselined cycle counts as baselined.
46. Which operators count as decision points in [[FR-130-record-the-cyclomatic-complexity-of-methods]]? → Kotlin's Elvis `?:` and Dart's `??`, not the safe call `?.` (recommended option).
47. How does [[FR-129-evaluate-change-coupling-and-hotspots-from-the-git-history]] read the history? → Git on the `PATH` for this evaluation model only, with every setting that can run a program turned off, and Git's own rename detection (recommended option).
48. Does [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]] go on a release? → All of it on m11: the viewer's evaluation panel, the panel of removed dependencies and the MCP tool `evaluate`.
49. Are GOAL-002 to GOAL-005 and FR-057 accepted? → The four goals only (recommended option).
50. A fresh review followed. How does the viewer's evaluation panel handle the criteria that depend on rules, which the viewer cannot check? → They keep the values of the scan and are marked as needing a new scan once the user edits the view (recommended option).
51. Where do the roles of views and the interfaces of groups come from in the viewer? → From the architecture file, as rules do: the viewer shows them but does not edit them (recommended option).

## Decisions in the opening round
- Every requirement of level `requirement` is on exactly one release entry, and each release holds one topic. Eight `shipped-` releases group the delivered requirements. The requirements under Unscheduled in `docs/roadmap.md` are the exception, until the maintainer schedules them.
- Each planned release ends with a new tag that raises the minor version. Releases with the same number share one tag, pushed once all of them are delivered. Only the maintainer pushes a tag.
- A fix-only patch tag may come between planned releases at any time and shifts no planned tag.
- m10, answers at a glance, stays after m9.
- The goals' horizons name the date of the tag that delivered them.
- FR-058 and FR-059 become plans, on m11 with tag `v0.10.0`.
- FR-058 measures coupling (Ca, Ce, instability per module and package) and cycles (number and largest size per level) in its first version, chosen on the agent's advice. ACD, NCCD and the violations per rule stay out. Item 21 later moved coupling to the groups of a view and the modules, and item 20 moved the size balance to [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]].
- The trend of a metric is the change against an earlier model given with `--before`. Nothing is stored between scans.
- In the diff, a dependency whose line only moved is not a change. `depviewer diff` takes two models and runs no Git.
- Metrics and diff are on the command line as text and JSON, and also in the viewer (not the recommended option, which was the command line only).
- Open a pull request once the source record and ISS-025 are done.
