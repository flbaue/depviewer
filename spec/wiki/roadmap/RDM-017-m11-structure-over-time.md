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
targets: [{"to": "[[FR-058-compute-structure-metrics-and-trends]]"}, {"to": "[[FR-059-diff-two-scans-or-branches]]"}, {"to": "[[FR-120-check-limits-on-cycle-size-and-the-growth-of-coupling]]"}]
uses: []
---

# m11: structure over time

**Deliverable.** depviewer measures how the structure changes: `depviewer metrics` gives the coupling of each module and package, the cycles of each level, the share of dependencies that break a rule and the size balance, and with `--before` an earlier model how they changed. `depviewer diff` compares two models and shows the dependencies and violations a change added and removed. The viewer shows both. `check` takes limits on the size of a cycle, and with `--before` stops new dependencies between groups and cycles larger than the largest earlier one. When it is delivered, the maintainer tags it. The tag is planned as `v0.10.0`.
