---
id: FR-121
type: functional-requirement
title: Show evaluation results in the viewer and over MCP
status: draft
created: 2026-12-14
updated: 2026-12-22
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]", "[[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]"]
related: ["[[ISS-027-check-the-mmi-table-of-fr-122-against-lilienthal-s-book]]", "[[ISS-069-evaluation-in-the-viewer-would-compute-the-scores-a-second-t]]"]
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

- **The viewer shows the evaluation** of [[FR-122-evaluate-with-the-modularity-maturity-index]] in a panel: each criterion with its value and score, the sub-categories, the categories, and the MMI with its range, or the reason it has none. It recomputes the criteria that depend on the grouping, the assigned code and the size ratios, while the user edits a view, as well as the proportions and cycles. The criteria that depend on rules or interfaces, 1.2.1, 2.1.1, 2.1.2 and 3.2, keep the values of the scan. Whenever the groups or assignments of a view with a role differ from those of the architecture file the scan read, also through a view stored in the browser, the panel marks these criteria as needing a new scan, and with them every sub-category, category and MMI that includes one. Roles and interfaces come from the architecture file, as rules do: the panel shows them, the viewer does not edit them, keeps them when it exports views and gives a copied view none. The panel leaves test code out and counts externals as `evaluate mmi` does without `--tests`, whatever the viewer's toggles show. `scripts/check.sh` checks that the viewer and `depviewer evaluate mmi` give the same values on the fixture. The reviewer criteria are those of the file the scan takes with `--reviewer <file>`, read as `evaluate mmi` reads it, so an invalid file makes the scan exit 2. Without it they are the defaults. The thresholds may still change with [[ISS-027-check-the-mmi-table-of-fr-122-against-lilienthal-s-book]] ([[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]). A later evaluation model with values per element, such as the coupling of [[FR-124-evaluate-with-the-package-metrics-of-robert-c-martin]], shows them next to the rows of its elements.
- **The panel shows the change** after a scan with `--before <model>`: each value and score with its earlier one, computed by the core at scan time and not updated by edits.
- **A panel of removed dependencies** lists those whose elements no longer exist, which [[FR-059-diff-two-scans-or-branches]] cannot draw as arcs, each with its two elements' names.
- **An MCP tool `evaluate`** runs `evaluate --format json` of [[FR-123-evaluate-the-architecture-with-an-evaluation-model]] and returns its JSON. It takes `name` (required), `folders` or `model`, `rules`, `before`, `classpath` and `title`, as the other tools take them, the new boolean `tests`, which passes `--tests`, and `reviewer`, which passes `--reviewer`, and a missing or unknown `name` is an error that lists the evaluation models.

> [!assumption] The arguments of the MCP tool are the agent's proposal.

Names in the panels come from scanned code and go through `esc()`. The persisted view keys do not change. The exported view format gains the optional `role` of a view and `interface` of a group, and the invariant in `viewer/AGENTS.md` names them.

## Acceptance criteria

The fixture's architecture file with `"role": "layers"` added to the view `layers`:

- [ ] The viewer of a scan of the fixture shows the MMI 5.73 in the yellow range and every criterion with the value and score `evaluate mmi` gives, and `scripts/check.sh` fails when one differs.
- [ ] After the user assigns `com.example.notify` to `app` in the viewer, criterion 1.1.2 shows 204 of 204 lines (score 10) without a new scan, and 2.1.1 keeps 1 of 46 type pairs, marked as needing a new scan, as are sub-category 2.1, hierarchy and the MMI.
- [ ] When the browser holds a stored view `layers` that assigns `com.example.notify` to `app` before the viewer opens a new scan, the panel marks 2.1.1 as needing a new scan from the start.
- [ ] After the role is removed from the architecture file, the panel of a new scan shows no MMI and names sub-category 2.1.
- [ ] The panel shows the role `layers` of the view and offers no control to change it, a view exported from the viewer and read back keeps the role, and a view copied in the viewer has none.
- [ ] With the viewer's tests toggle on, the panel still shows 1.1.2 as 138 of 204 lines.
- [ ] A scan with `--reviewer` a file holding `{"1.1.5": 7}` exits 2.
- [ ] A scan with `--reviewer` a file holding `{"1.1.5": 10}` shows the MMI 6.04.
- [ ] A scan of the changed fixture with `--before <model of the unchanged fixture>` shows the MMI change from 5.73 to 5.28.
- [ ] With `--before` an earlier model that also holds a class `Extra` in `com.example.app` with a dependency on `Order`, the panel of removed dependencies lists `Extra` → `Order`.
- [ ] An earlier model edited to hold a class named `<b>X</b>` with a dependency on `Order`, given with `--before`, shows `<b>X</b>` → `Order` as text in the panel of removed dependencies.
- [ ] The MCP tool `evaluate` with `name` `mmi` and `model` the fixture's model returns the JSON of `evaluate mmi --format json --model` with that model, and with `name` `nope` it returns an error that lists `mmi`.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
