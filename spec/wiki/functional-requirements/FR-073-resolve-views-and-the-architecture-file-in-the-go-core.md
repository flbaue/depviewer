---
id: FR-073
type: functional-requirement
title: "Resolve views and the architecture file in the Go core"
status: review
created: 2026-11-28
updated: 2026-12-26
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-043-chat-the-go-core-writes-the-same-data-not-the-same-bytes]]", "[[SRC-045-chat-decisions-on-the-plan-and-the-reviews-of-fr-074]]"]
related: ["[[ISS-016-may-a-group-have-the-empty-id]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-071-ship-the-scanner-core-as-one-go-binary]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
lane: backbone
order: 17
goal: []
delivery: implemented
delivery-checked: "2026-12-26T16:13:48+00:00"
---

# Resolve views and the architecture file in the Go core

## Rationale

Selectors are resolved only in the core ([[CON-005-selectors-are-resolved-only-in-the-scanner-core]]), so the core must put every element in the group that the architecture file gives it. The viewer, `check` and `query allowed` build on that result.

## Requirement

The Go core reads the architecture file ([[FR-026-read-the-architecture-file]]), matches selectors ([[FR-027-select-code-by-patterns]]), decides each element's group ([[FR-028-decide-each-elements-group-by-precedence]]) and embeds the resolved views in the viewer of a scan ([[FR-157-show-the-architecture-on-every-scan]]). The viewer decides the same groups as the core. For this, a Go test writes 300 random views that `test/checks/viewer_decide.mjs` reads ([[FR-041-show-pattern-assignments-as-by-pattern]]).

Odd input follows Go ([[FR-071-ship-the-scanner-core-as-one-go-binary]]):

- **Selectors.** `package:**.**` selects every package. A glob with a character above U+FFFF matches names with that character, and `**` matches a line break.
- **View ids** are the same when they are the same JSON value, so the ids `0` and `-0` are used twice. Only the checked view gets its violations, not one whose id prints the same.
- **JSON** such as `+1` or a raw tab in a string is malformed ([[DR-002-the-scanner-core-is-a-static-go-binary]]). A lone surrogate escape such as `"\ud83d"` is read as U+FFFD.
- **A group with the empty id** is rejected ([[ISS-016-may-a-group-have-the-empty-id]]).

**History.** This was slice 2 of [[FR-071-ship-the-scanner-core-as-one-go-binary]]. Until 2026-12-26 the criteria compared the Go core with the Java core, and they passed on 2026-12-05. [[FR-075-replace-the-java-core-with-the-binary]] removed the Java core, so the maintainer chose criteria that can be checked without it.

## Acceptance criteria

- [ ] A scan of `test/fixture` with `--rules test/fixture-views.json` embeds the view Layers. With `--rules test/fixture-architecture.json` it embeds the groups that the patterns give and the violations that `check` reports.
- [ ] The Go tests of selectors, assignments and precedence pass on the models of the fixtures, and `viewer_decide.mjs` finds the same groups in the viewer for the 300 random views.
- [ ] A scan with an architecture file that cannot be read, is not UTF-8, is malformed JSON or is not a valid architecture file exits 2, names the file and writes no viewer.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
