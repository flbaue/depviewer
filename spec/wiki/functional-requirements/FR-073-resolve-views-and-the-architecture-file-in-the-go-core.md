---
id: FR-073
type: functional-requirement
title: "Resolve views and the architecture file in the Go core"
status: review
created: 2026-11-28
updated: 2026-12-01
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]"]
related: ["[[ISS-016-may-a-group-have-the-empty-id]]"]
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-071-ship-the-scanner-core-as-one-go-binary]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Should
release: unscheduled
lane: backbone
order: 17
goal: []
delivery: implemented
delivery-checked: "2026-12-01T15:53:13Z"
---

# Resolve views and the architecture file in the Go core

## Rationale

Slice 2 of [[FR-071-ship-the-scanner-core-as-one-go-binary]]. Selectors are resolved only in the core ([[CON-005-selectors-are-resolved-only-in-the-scanner-core]]), so the Go core must resolve them exactly as the Java core does.

## Requirement

The Go core reads the architecture file ([[FR-026-read-the-architecture-file]]), matches selectors ([[FR-027-select-code-by-patterns]]), decides each element's group ([[FR-028-decide-each-elements-group-by-precedence]]) and embeds the resolved views with `--views`. `test/checks/SelectorCheck.java`, `AssignCheck.java` and `DecideCheck.java` are ported to Go tests, and the Go version of `DecideCheck` writes the 300 random views that `test/checks/viewer_decide.mjs` reads ([[FR-041-show-pattern-assignments-as-by-pattern]]).

Intended differences: as in [[FR-072-scan-with-the-go-core]], the Go core reads the architecture file with `encoding/json` ([[DR-002-the-scanner-core-is-a-static-go-binary]]). Both cores exit 1 on malformed JSON, but the reason is worded differently, and JSON that only the Java core's own reader accepts, such as `+1`, `01`, an unknown escape or a raw tab in a string, is malformed for the Go core. `scripts/check.sh` checks malformed JSON on the Go core alone. The Go core writes numbers as `Double.toString` does from JDK 19 on, so the Java core on JDK 17 writes some numbers differently, in the viewer and in messages (`1e23` as `9.999999999999999E22`, the Go core as `1.0E23`). The Go core reads a lone surrogate escape such as `"\ud83d"` as U+FFFD. Two ids that differ only in lone surrogates are therefore equal for it, and with patterns or rules it writes the viewer where the Java core fails to. A group with the empty id is open in [[ISS-016-may-a-group-have-the-empty-id]].

## Acceptance criteria

- [x] `--views test/fixture-views.json` and `--views test/fixture-architecture.json` on `test/fixture` give the same HTML from both cores apart from `generated`.
- [x] The 300 random views of `test/checks/DecideCheck.java` resolve to the same groups in both cores.
- [x] The Go ports of `SelectorCheck`, `AssignCheck` and `DecideCheck` pass, and `viewer_decide.mjs` passes on the views the Go `DecideCheck` writes.
- [x] `--views` with an architecture file that cannot be read, or that is valid JSON but not a valid architecture file, gives the same message and exit code from both cores. With malformed JSON, the Go core exits 1 with an `invalid JSON` message.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
