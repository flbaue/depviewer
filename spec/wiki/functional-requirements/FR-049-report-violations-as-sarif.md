---
id: FR-049
type: functional-requirement
title: Report violations as SARIF
status: review
created: 2026-11-27
updated: 2026-12-08
sources: ["[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-079-run-the-check-in-a-github-action]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-048-review-only-what-a-change-touches]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
release: delivered
lane: backbone
order: 1
goal: []
delivery: implemented
delivery-checked: "2026-12-08T12:37:31Z"
---

# Report violations as SARIF

## Rationale

Code-review tools show SARIF results as annotations on the changed lines.

## Requirement

`check --format sarif` writes SARIF 2.1.0 with one result per violation, at the file and line of the text report ([[FR-037-report-violations-as-text]]). A rule has the id `<view>/<rule>`, with a `/` or `%` in either id escaped. When `check` scans, a path is relative to the current folder, else it is the model's path. A violation without a line is at line 1 of its file, and one without a file at line 1 of the architecture file. With `--baseline`, each result says whether it is new.

## Acceptance criteria

- [ ] A pull request that adds a layer violation shows an annotation at the offending line.

## Hierarchy

- **Parent:** [[FR-048-review-only-what-a-change-touches]]
- **Children:** none.
