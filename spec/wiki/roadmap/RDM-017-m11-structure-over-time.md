---
id: RDM-017
type: roadmap-entry
title: "m11: structure over time"
status: draft
created: 2026-12-13
updated: 2026-12-14
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "m11-structure-over-time"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-058-compute-structure-metrics-and-trends]]"}, {"to": "[[FR-059-diff-two-scans-or-branches]]"}, {"to": "[[FR-120-allow-small-cycles-and-flag-new-dependencies-between-groups]]"}]
uses: []
---

# m11: structure over time

**Deliverable.** depviewer measures how the structure changes: `depviewer metrics` gives the coupling between the groups of a view and between modules, the cycles of each level and the share of dependencies that break a rule between groups, and with `--before` how they changed against an earlier model. `depviewer diff` shows the dependencies a change added and removed, rolled up to a level, and the violations it added and resolved, and the viewer colours the added and removed arcs. `no-cycles` takes a limit on the size of a cycle, and `no-growth` warns on each new pair of groups. The GitHub Action takes the earlier model. When it is delivered, the maintainer tags it. The tag is planned as `v0.10.0`.
