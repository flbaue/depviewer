---
id: SRC-059
type: source
title: "Chat: roadmap by topic and a tag per release"
status: ingested
created: 2026-12-14
updated: 2026-12-14
tags: [source]
source-type: transcript
origin: "raw/ingested/2026-12-14-chat-roadmap-by-topic-and-a-tag-per-release.md"
captured: "2026-12-14"
sha256: 29f283158ad6efa984cb4e92bcb0c275ff521761e848a1146579076f88f270c8
ingested-pages: ["[[RDM-002-m6-easy-start]]", "[[RDM-003-m7-more-languages]]", "[[RDM-004-m8-explore-and-share]]", "[[RDM-005-m9-build-and-speed]]", "[[RDM-006-shipped-scanning]]", "[[RDM-007-shipped-languages]]", "[[RDM-008-shipped-explore-the-structure]]", "[[RDM-009-shipped-views-and-the-architecture-file]]", "[[RDM-010-shipped-rules-and-check]]", "[[RDM-011-shipped-agent-interface]]", "[[RDM-012-shipped-code-review]]", "[[RDM-013-shipped-one-go-binary]]", "[[RDM-014-m6-mixed-repositories]]", "[[RDM-015-m9-scan-speed-and-the-cache]]", "[[RDM-016-m10-answers-at-a-glance]]", "[[RDM-017-m11-structure-over-time]]", "[[FR-057-measure-and-compare-structure-over-time]]", "[[FR-058-compute-structure-metrics-and-trends]]", "[[FR-059-diff-two-scans-or-branches]]", "[[FR-120-check-limits-on-cycle-size-and-the-growth-of-coupling]]", "[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]", "[[GOAL-003-ai-agents-check-and-explain-their-own-changes]]", "[[GOAL-004-one-answer-in-every-interface]]", "[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]", "[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
---

# Chat: roadmap by topic and a tag per release

The maintainer's requests of 2026-12-13 and 2026-12-14 to put every requirement on a release grouped by topic and to end each release with a tag, and the answers to the open points, among them the clarified FR-058 and FR-059.

## Closing round
1. How does the viewer get the earlier model for the change of the metrics ([[FR-058-compute-structure-metrics-and-trends]]) and the added and removed arcs ([[FR-059-diff-two-scans-or-branches]])? → A scan with `--before <model>` writes them into the viewer, so the core computes them once (recommended option).
2. May [[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]] close, with the goals' horizons naming the delivering tag (`v0.1.0` for GOAL-002, GOAL-004 and GOAL-005, `v0.2.0` for GOAL-003) and the entries citing this source? → Yes. The four goals go back to `review` (recommended option).
3. Should `check` get rules on the metrics? → Yes, a new requirement, [[FR-120-check-limits-on-cycle-size-and-the-growth-of-coupling]] (not the recommended option, which was not now).
4. Which metric rule kinds? → The maintainer asked for advice. The agent advised against a fixed limit on instability, since the right number is hard to pick and `layers` and `allow-only` already guard the direction, and for a limit on the size of a cycle and a ratchet with `check --before`. The maintainer chose `max-cycle-size` and the ratchet (recommended option).
5. What does a metric rule measure? → The groups of the rule's view, as the other rules do (recommended option).
6. Which release gets the metric rules? → m11, with the metrics, tag `v0.10.0` (recommended option).
7. The maintainer asked which metrics Carola Lilienthal recommends for long-lived architectures. The agent named her Modularity Maturity Index (modularity, hierarchy, pattern consistency), and from it the share of elements in cycles, the share of violating dependencies and the size balance. Which of them does [[FR-058-compute-structure-metrics-and-trends]] add? → All three.
8. Do external packages count in Ce ([[FR-058-compute-structure-metrics-and-trends]])? → No, only the project's own modules and packages (recommended option).
9. How is a `no-growth` violation of a group's coupling reported ([[FR-120-check-limits-on-cycle-size-and-the-growth-of-coupling]])? → One violation per new pair of innermost groups, placed at its references, fingerprinted by view, rule and the two groups (recommended option).
10. The remaining details, settled as the agent proposed (recommended option): `max-cycle-size` checks ungrouped code and takes `within` like `no-cycles`. Rules leave test code out by default, `metrics` counts it unless `--no-tests`. `query allowed` answers for both rules. The viewer draws a removed dependency only when both its elements still exist and lists the others in a panel ([[FR-059-diff-two-scans-or-branches]]).

## Decisions in the opening round
- Every requirement of level `requirement` is on exactly one release entry, and each release holds one topic. Eight `shipped-` releases group the delivered requirements.
- Each planned release ends with a new tag that raises the minor version. Releases with the same number share one tag, pushed once all of them are delivered. Only the maintainer pushes a tag.
- A fix-only patch tag may come between planned releases at any time and shifts no planned tag.
- m10, answers at a glance, stays after m9.
- The goals' horizons name the date of the tag that delivered them.
- FR-058 and FR-059 become plans, on m11 with tag `v0.10.0`.
- FR-058 measures coupling (Ca, Ce, instability per module and package) and cycles (number and largest size per level) in its first version, chosen on the agent's advice. ACD, NCCD and the violations per rule stay out.
- The trend of a metric is the change against an earlier model given with `--before`. Nothing is stored between scans.
- In the diff, a dependency whose line only moved is not a change. `depviewer diff` takes two models and runs no Git.
- Metrics and diff are on the command line as text and JSON, and also in the viewer (not the recommended option, which was the command line only).
- Open a pull request once the source record and ISS-025 are done.
