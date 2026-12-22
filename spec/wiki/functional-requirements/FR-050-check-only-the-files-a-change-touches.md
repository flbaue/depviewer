---
id: FR-050
type: functional-requirement
title: Check only the files a change touches
status: review
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]"]
related: ["[[ISS-036-how-can-ci-catch-new-violations-in-unchanged-callers]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-048-review-only-what-a-change-touches]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 2
goal: []
delivery: implemented
delivery-checked: "2026-12-22T19:30:00Z"
---

# Check only the files a change touches

## Rationale

Checking only changed files gives a focused result.

## Requirement

`check --changed <file>` takes a list of changed files, one path per line (`-` reads stdin), and reports only violations whose source is in them: the source of a rule between groups, any reference of a cycle, or an ungrouped element or a file below it that the rule checks. A path names a file when it is the path [[FR-049-report-violations-as-sarif]] gives it, or for modules of one name, which are one module in the model, its path in any of their folders. With `--model`, it also names a file when it ends with `/` and the model's path. An empty list reports nothing, with a note on stderr. A cycle is reported at its first reference from a listed file, and an ungrouped element at its first listed file. The scan still reads the whole project. `--changed` with `--update-baseline` exits 2.

## Acceptance criteria

- [ ] Given only `Order.java`, the fixture reports `layering` and nothing from other files.

## Hierarchy

- **Parent:** [[FR-048-review-only-what-a-change-touches]]
- **Children:** none.
