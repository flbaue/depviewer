---
id: FR-123
type: functional-requirement
title: Evaluate the architecture with an evaluation model
status: draft
created: 2026-12-14
updated: 2026-12-14
sources: ["[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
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

`depviewer evaluate <name> [--rules <file>] [--view <id>] [--before <model>] [--tests] [--format text|json] (<project-dir>... | --model <deps.json>)` evaluates the code with the evaluation model `<name>`. Without a name it lists the evaluation models, each with one line and the source it follows ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

- **One requirement per evaluation model.** Each names its measures, their units and its source. This requirement builds the command, and [[FR-122-evaluate-with-the-modularity-maturity-index]] the first model, `mmi`.
- **Input as `check` takes it.** It scans the project folders with the scan options of `check` (`--cp`, `--classes`, `--trust-project`, `--title`) or reads `--model`. The architecture file is found as `check` finds it, and with `--model` only through `--rules`. An evaluation model whose measures need an architecture file exits 2 without one and names the missing file.
- **Views.** It gives one block per view of the architecture file, or only the view `--view` names. A measure that needs rules, such as a share of violations, is "–" on a view without rules.
- **Test code** is left out unless `--tests`. `--no-tests` is accepted and changes nothing, so the flag of `check` and `query` works here too. A violation counts only where `check` with the same options reports it, so a rule with `tests: false` adds none from test code.
- **Change.** With `--before <model>` each value shows its earlier value and the change. The earlier model is grouped with the current architecture file. When the `analysis` of the two models names other tools or extractor versions, it warns that some changes may come from the scanner. Nothing is stored between runs: a trend over a longer time needs the team to keep the earlier models, and `docs/usage.md` says so.
- **Output.** Text, or JSON with `--format json`: `format` (1), `evaluation` (the name), and `views`, each with `view` and `measures`. A measure has `id`, `element` (the group, module, package or file it is about, or none), `value`, `before` with `--before`, and `unit`. The text rounds ratios to two decimals, and JSON keeps them unrounded. A value that cannot be computed, such as 0 of 0, is "–" in the text and null in JSON.
- **Exit code** 0, or 2 on misuse, an unknown evaluation model, a failed scan or an invalid model or architecture file, as `check` and `query` exit.

It gives values only, no score. Showing the results in the viewer and the MCP tool are [[FR-121-show-evaluation-results-in-the-viewer-and-over-mcp]].

## Acceptance criteria

- [ ] `depviewer evaluate` lists `mmi` with its source and exits 0, and `depviewer evaluate nope` exits 2 and lists the known evaluation models.
- [ ] On the fixture with its architecture file, `evaluate mmi` on the project folder and `evaluate mmi --model <its model> --rules test/fixture-architecture.json` print the same values.
- [ ] `evaluate mmi --model <model of the fixture>` without `--rules` exits 2 and names the missing architecture file.
- [ ] With an architecture file that also holds a view without rules, it prints one block per view, and that view's violation share is "–". With `--view layers` it prints only the block of `layers`.
- [ ] `--no-tests` prints the same as no flag, and `--tests` changes the code in modules of `layers` from 138 of 204 lines to 152 of 232.
- [ ] With `--before` a model whose `analysis` names another extractor version, it prints the warning.
- [ ] `--format json` holds the values of the text under the fields above: where the text shows 1.72, JSON holds 56 / 32.5 unrounded.
- [ ] A project folder that does not exist and an architecture file that is not valid JSON each exit 2.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none. The evaluation models are requirements of their own under the same parent.
