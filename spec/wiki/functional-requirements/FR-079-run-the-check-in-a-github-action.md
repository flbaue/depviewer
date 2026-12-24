---
id: FR-079
type: functional-requirement
title: "Run the check in a GitHub Action"
status: review
created: 2026-12-06
updated: 2026-12-24
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-049-report-violations-as-sarif]]", "[[FR-145-report-the-gaps-of-a-scan-in-check]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-048-review-only-what-a-change-touches]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 3
goal: []
delivery: implemented
delivery-checked: "2026-12-24T02:16:03+00:00"
---

# Run the check in a GitHub Action

## Rationale

Today every team writes its own CI job for `check`. A ready-made action makes the check one step in a workflow.

## Requirement

The repository ships a GitHub Action, `action.yml`, that installs the release binary, runs `check` with an optional baseline and uploads the report as SARIF, so violations show as annotations on the pull request. Without the upload, the action writes the annotations itself. A report of a scan that skipped code is not uploaded, because GitHub would show the alerts of that code as fixed. The step then names what was skipped, and fails unless `allow-incomplete` is set ([[FR-145-report-the-gaps-of-a-scan-in-check]]). On a pull request it can check only the changed files ([[FR-050-check-only-the-files-a-change-touches]]).

## Acceptance criteria

- [x] On a copy of the fixture with a committed baseline, the workflow passes without a change and fails with an annotation at `OrderService.java:21` after `OrderService.place` starts to call `InMemoryOrderRepository.save`.

## Hierarchy

- **Parent:** [[FR-048-review-only-what-a-change-touches]]
- **Children:** none.
