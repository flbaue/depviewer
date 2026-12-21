---
id: FR-121
type: functional-requirement
title: Show evaluation results in the viewer and over MCP
status: draft
created: 2026-12-14
updated: 2026-12-14
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]", "[[BB-015-mcp-server]]"]
priority: Could
lane: backbone
order: 13
goal: ["[[GOAL-004-one-answer-in-every-interface]]", "[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Show evaluation results in the viewer and over MCP

## Rationale

The values of an evaluation model help most while a user draws groups in the viewer, and agents want them as one tool call. The maintainer put both on m11 with the first evaluation model ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

- **The viewer shows the evaluation** of [[FR-122-evaluate-with-the-modularity-maturity-index]] in a panel: each criterion with its value and score, the sub-categories, the categories, and the MMI with its range, or the reason it has none. It computes them from the current grouping, roles and rules, so they stay right while the user edits a view, and `scripts/check.sh` checks that the viewer and `depviewer evaluate mmi` give the same values on the fixture. The reviewer criteria are those of the `--reviewer` file given to the scan, else the defaults. A later evaluation model with values per element, such as the coupling of [[FR-124-evaluate-with-the-package-metrics-of-robert-c-martin]], shows them next to the rows of its elements.
- **The panel shows the change** after a scan with `--before <model>`: each value and score with its earlier one, computed by the core at scan time and not updated by edits.
- **A panel of removed dependencies** lists those whose elements no longer exist, which [[FR-059-diff-two-scans-or-branches]] cannot draw as arcs, each with its two elements' names.
- **An MCP tool `evaluate`** wraps [[FR-123-evaluate-the-architecture-with-an-evaluation-model]] and returns its JSON.

Names in the panels come from scanned code and go through `esc()`. The persisted view keys and the exported view format do not change.

## Acceptance criteria

The fixture's architecture file with `"role": "layers"` added to the view `layers`:

- [ ] The viewer of a scan of the fixture shows the MMI 5.73 in the yellow range and every criterion with the value and score `evaluate mmi` gives, and `scripts/check.sh` fails when one differs.
- [ ] After the user assigns `com.example.notify` to `app` in the viewer, criterion 1.1.2 shows 204 of 204 lines (score 10) without a new scan.
- [ ] After the user removes the role from the view, the panel shows no MMI and names sub-category 2.1.
- [ ] A scan with `--reviewer` a file holding `{"1.1.5": 10}` shows the MMI 6.04.
- [ ] A scan of the changed fixture with `--before <model of the unchanged fixture>` shows the MMI change from 5.73 to 5.28.
- [ ] With `--before` an earlier model that also holds a class `Extra` in `com.example.app` with a dependency on `Order`, the panel of removed dependencies lists `Extra` → `Order`.
- [ ] A class named `<b>X</b>` in the fixture appears as text in both panels.
- [ ] The MCP tool `evaluate` with `name` `mmi` returns the JSON of `evaluate mmi --format json`.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
