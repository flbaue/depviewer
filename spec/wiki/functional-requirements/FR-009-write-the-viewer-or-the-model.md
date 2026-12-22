---
id: FR-009
type: functional-requirement
title: Write the viewer or the model
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-008-usage-reference]]"]
related: ["[[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Must
lane: backbone
order: 8
goal: []
delivery: outdated
delivery-checked: "2026-12-06T09:43:02Z"
---

# Write the viewer or the model

## Rationale

The result must be shareable without setup ([[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]) and readable by tools.

## Requirement

`-o` writes `.html` or `.htm` (default `deps.html`): the viewer with the model embedded, plus views with `--views`. A `.json` name writes the model only. The extension may be in any case. Any other name exits 2 ([[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]]). `--title` sets the title, `--no-tests` leaves out test sources, `--template` picks another viewer template.

**Changed since delivery.** [[FR-108-build-depviewer-from-a-clone-like-a-release]] removed the wrapper `./depviewer` that the criteria name. The commands now start with `depviewer`.

## Acceptance criteria

- [ ] `./depviewer -o out.html test/fixture` writes one file that opens offline from `file://`.
- [ ] `./depviewer -o out.json test/fixture` writes the model in the format of [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]].
- [ ] `-o deps.JSON` writes the model, `-o deps.htm` and `-o deps.HTML` the viewer.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
