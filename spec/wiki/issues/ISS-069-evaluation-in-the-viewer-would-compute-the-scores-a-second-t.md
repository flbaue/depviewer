---
id: ISS-069
type: issue
title: Evaluation in the viewer would compute the scores a second time
status: resolved
created: 2026-12-22
updated: 2026-12-23
sources: []
related: ["[[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]]", "[[QR-014-the-viewer-ci-and-agents-agree-on-groups-and-rule-violations]]"]
tags: [issue]
severity: minor
kind: risk
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-23
---

# Evaluation in the viewer would compute the scores a second time

**What's unresolved.** [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]] lets the viewer recompute evaluation criteria while the user edits a view. Is that worth a second implementation in JavaScript?

**Affects.** [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]], [[QR-014-the-viewer-ci-and-agents-agree-on-groups-and-rule-violations]], [[FR-122-evaluate-with-the-modularity-maturity-index]].

**Context / evidence.**
- Two parts of the core exist twice already. `decide()` (`viewer/20-data.js:223`) mirrors `Resolve` (`internal/arch/resolve.go:48`), and `test/checks/viewer_decide.mjs` compares them. The search for cycles is in `viewer/30-analysis.js:41` and `internal/arch/cycles.go:130`.
- [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]] adds the assigned code, the size ratios, the proportions and the cycles, and requires `scripts/check.sh` to compare the values. Other criteria keep the values of the scan and are marked after an edit.
- [[QR-014-the-viewer-ci-and-agents-agree-on-groups-and-rule-violations]] requires the interfaces to agree on groups and violations. Each second implementation is a place where they can differ.

**Options.**
1. Show only the scores the core computed, and mark the whole evaluation as needing a new scan after an edit. (Recommended: one implementation, and one rule for the user.) The user then sees the effect of an edit only after a scan, and [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]] loses the criterion that expects 204 of 204 lines without one.
2. Keep [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]] and compare both implementations on random views, as for `decide()`.
3. Compile the core to WebAssembly and embed it. One implementation with live values, but every viewer file grows by the size of that module.

**Resolution.** The maintainer decided on 2026-12-23 ([[SRC-071-chat-edit-mode-and-a-read-only-viewer]]): the core computes all scores. The viewer shows those of the scan, and in edit mode ([[FR-149-shape-the-architecture-in-edit-mode]]) the core computes them again after each change. No second implementation is needed, and the user still sees the effect of an edit at once.
