---
id: FR-079
type: functional-requirement
title: "Run the check in a GitHub Action"
status: review
created: 2026-12-06
updated: 2026-12-08
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: ["[[FR-049-report-violations-as-sarif]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-048-review-only-what-a-change-touches]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: delivered
lane: backbone
order: 3
goal: []
delivery: implemented
delivery-checked: "2026-12-08T11:35:34Z"
---

# Run the check in a GitHub Action

## Rationale

Today every team writes its own CI job for `check`. A ready-made action makes the check one step in a workflow.

## Requirement

The repository ships a GitHub Action, `action.yml`, that installs the release binary, runs `check` with an optional baseline and uploads the report as SARIF, so violations show as annotations on the pull request. Without the upload, the action writes the annotations itself. On a pull request it can check only the changed files ([[FR-050-check-only-the-files-a-change-touches]]).

## Acceptance criteria

- [ ] On a copy of the fixture with a committed baseline, the workflow passes without a change and fails with an annotation at `OrderService.java:21` after `OrderService.place` starts to call `InMemoryOrderRepository.save`.

## Hierarchy

- **Parent:** [[FR-048-review-only-what-a-change-touches]]
- **Children:** none.
