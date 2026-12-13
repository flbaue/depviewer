---
id: RDM-010
type: roadmap-entry
title: "shipped: rules and check"
status: draft
created: 2026-12-13
updated: 2026-12-13
sources: []
related: ["[[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]]"]
tags: [roadmap-entry]
kind: "release"
release-key: "shipped-rules-and-check"
target-date:
responsible: "[[STK-004-maintainer]]"
targets: [{"to": "[[FR-030-enforce-a-layer-order]]"}, {"to": "[[FR-031-forbid-allow-only-or-separate-dependencies]]"}, {"to": "[[FR-032-report-cycles-as-violations]]"}, {"to": "[[FR-033-require-every-element-to-be-grouped]]"}, {"to": "[[FR-034-exempt-test-sources-by-default]]"}, {"to": "[[FR-036-provide-the-check-command-and-its-exit-codes]]"}, {"to": "[[FR-037-report-violations-as-text]]"}, {"to": "[[FR-038-report-violations-as-versioned-json]]"}, {"to": "[[FR-039-accept-existing-violations-in-a-baseline]]"}, {"to": "[[FR-041-show-pattern-assignments-as-by-pattern]]"}, {"to": "[[FR-042-mark-arcs-that-violate-a-rule]]"}, {"to": "[[FR-043-keep-rules-and-patterns-on-export]]"}]
uses: []
---

# shipped: rules and check

**Deliverable.** The architecture file holds rules: a layer order, forbidden, allowed-only and separated dependencies, no cycles and no ungrouped elements, with test sources exempt by default. The `check` command reports violations as text or versioned JSON with fixed exit codes and accepts existing violations in a baseline. The viewer shows the pattern assignments and marks arcs that break a rule, and keeps rules and patterns on export.

> [!assumption] The grouping by topic comes from the maintainer's request of 2026-12-13 in chat to put every requirement on a release grouped by topic. No source record holds it yet, see [[ISS-025-goal-horizons-and-roadmap-entries-name-no-existing-release-o]].
