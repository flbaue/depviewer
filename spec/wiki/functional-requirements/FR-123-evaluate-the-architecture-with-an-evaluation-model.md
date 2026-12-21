---
id: FR-123
type: functional-requirement
title: Evaluate the architecture with an evaluation model
status: draft
created: 2026-12-14
updated: 2026-12-21
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]", "[[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 4
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Evaluate the architecture with an evaluation model

## Rationale

Schools of architecture evaluation judge a structure by different measures. An evaluation model gives the measures of one school in one place, so a team picks the school it follows instead of single numbers ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## Requirement

`depviewer evaluate <name> [--rules <file>] [--view <id>] [--before <model>] [--tests | --no-tests] [--format text|json] (<project-dir>... | --model <deps.json>)` evaluates the code with the evaluation model `<name>`. Without a name it lists the evaluation models, each with one line and the source it follows ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

- **One requirement per evaluation model.** Each names its measures, their units, whether it gives scores, its options and its source, and whether it gives one block per view or one block for the whole project. This requirement builds the command, and [[FR-122-evaluate-with-the-modularity-maturity-index]] the first model, `mmi`.
- **Input as `check` takes it.** It scans the project folders with the scan options of `check` (`--cp`, `--classes`, `--trust-project`, `--title`) or reads `--model`. The architecture file is found as `check` finds it, and with `--model` only through `--rules`. An evaluation model that needs an architecture file exits 2 without one and names the missing file. `--view` limits a model that gives blocks per view to that view, and a model with one block for the whole project exits 2 with it.
- **Test code** is left out by default or with `--no-tests`, and counts with `--tests`. Both together exit 2. A violation counts only where `check` with the same options reports it, so a rule with `tests: false` adds none from test code.
- **Change.** With `--before <model>` each value and score shows its earlier value and the change. The earlier model is evaluated with the current architecture file. When the `analysis` of the two models names other tools or extractor versions, it warns that some changes may come from the scanner. Nothing is stored between runs: a trend over a longer time needs the team to keep the earlier models, and `docs/usage.md` says so.
- **Output.** Text, or JSON with `--format json`: `format` (1), `evaluation` (the name) and `blocks`. A block has `view` (null for a block of the whole project) and `measures`. A measure has `id`, `name`, `category` (the id of the measure it adds up to, or null), `element` (the group, module, package or file it is about, or null), `value`, `unit` (`percent`, `lines`, `count`, `ratio` or `score`), for a share also `count` and `of` (the part and the whole, such as 1 and 46) and `ofUnit` (`lines`, `types`, `type pairs`, `packages` or `methods`), `score` (0 to 10, or null) and `default` (true for a reviewer's default). With `--before` it also has `before`, `beforeCount`, `beforeOf` and `beforeScore`. Sub-categories, categories and the total are measures with the unit `score`, whose `value` and `score` hold the same number. The total has the id of the model, such as `mmi`, and `range` (`green`, `yellow` or `red`) when the model defines ranges, null when the total has no value. A measure without a value has `value` and `score` null. The text rounds the decimal value half up to two decimals, so 5.725 shows as 5.73, and JSON keeps the value unrounded.
- **Exit code** 0, or 2 on misuse, an unknown evaluation model, a failed scan or an invalid model or architecture file, as `check` and `query` exit.

Showing the results in the viewer and the MCP tool are [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]].

## Acceptance criteria

The fixture's architecture file with `"role": "layers"` added to the view `layers`:

- [ ] `depviewer evaluate` lists `mmi` with its source and exits 0, and `depviewer evaluate nope` exits 2 and lists the known evaluation models.
- [ ] `evaluate mmi` on the project folder and `evaluate mmi --model <its model> --rules <the architecture file>` print the same values.
- [ ] `evaluate mmi --model <model of the fixture>` without `--rules` exits 2 and names the missing architecture file.
- [ ] `--no-tests` prints the same as no flag, `--tests` changes criterion 1.1.2 from 138 of 204 lines to 152 of 232, and `--tests --no-tests` exits 2.
- [ ] With `--before` a model whose `analysis` names another extractor version, it prints the warning.
- [ ] In `--format json`, criterion 1.1.2 has `value` 67.647…, `count` 138, `of` 204, `ofUnit` `lines`, `unit` `percent` and `score` 0, criterion 2.1.1 with `--before` has `count` 2, `of` 47, `beforeCount` 1 and `beforeOf` 46, criterion 1.1.4 has `value` 0.8235… where the text shows 0.82, and the measure `mmi` has `unit` `score`, `value` and `score` 5.725, which the text shows as 5.73, and `range` `yellow`.
- [ ] `evaluate mmi --view layers` exits 2, because `mmi` gives one block for the whole project.
- [ ] A project folder that does not exist and an architecture file that is not valid JSON each exit 2.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none. The evaluation models are requirements of their own under the same parent.
