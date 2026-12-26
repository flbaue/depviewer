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
delivery-checked: "2026-12-05T10:23:01Z"
---

# Resolve views and the architecture file in the Go core

## Rationale

Slice 2 of [[FR-071-ship-the-scanner-core-as-one-go-binary]]. Selectors are resolved only in the core ([[CON-005-selectors-are-resolved-only-in-the-scanner-core]]), so the Go core must put every element of the fixtures, and of a valid architecture file without the odd input below, in the group the Java core puts it in.

## Requirement

The Go core reads the architecture file ([[FR-026-read-the-architecture-file]]), matches selectors ([[FR-027-select-code-by-patterns]]), decides each element's group ([[FR-028-decide-each-elements-group-by-precedence]]) and embeds the resolved views with `--views`. `test/checks/SelectorCheck.java`, `AssignCheck.java` and `DecideCheck.java` are ported to Go tests. The Go core resolves the 300 random views of the Java `DecideCheck` to the groups the Java core gives, and the Go version of `DecideCheck` writes 300 random views of its own that `test/checks/viewer_decide.mjs` reads ([[FR-041-show-pattern-assignments-as-by-pattern]]).

Where the Java core's result comes from the JDK, the Go core gives Go's result ([[FR-071-ship-the-scanner-core-as-one-go-binary]]). `package:**.**` selects every package, where the Java core selects almost nothing. A glob with a character above U+FFFF matches names with that character, and `**` matches a line break. View ids are the same when they are the same JSON value, so the view ids `0` and `-0` are used twice for the Go core and not for the Java core. JSON that only the Java core's own reader accepts, such as `+1` or a raw tab in a string, is malformed for the Go core ([[DR-002-the-scanner-core-is-a-static-go-binary]]), and the Go core reads a lone surrogate escape such as `"\ud83d"` as U+FFFD. The Java core also gives a checked view's violations to a view whose id prints the same, such as a view with the id `1` beside one with `"1.0"`, or a view without an id beside one with `"null"`. The Go core gives them only to the checked view. Both cores reject a group with the empty id ([[ISS-016-may-a-group-have-the-empty-id]]).

**Changed since delivery.** [[FR-157-show-the-architecture-on-every-scan]] replaced `--views` with `--rules`. A scan now also finds `architecture.json` in the first folder, and an invalid file exits 2 instead of 1. The criteria describe the comparison with the Java core, which had `--views`.

## Acceptance criteria

- [x] `--views test/fixture-views.json` and `--views test/fixture-architecture.json` on `test/fixture` give the same data from both cores ([[FR-071-ship-the-scanner-core-as-one-go-binary]]).
- [x] The Go ports of `SelectorCheck`, `AssignCheck` and `DecideCheck` pass, the Go core gives the Java `DecideCheck`'s views the same groups and embeds them with the same data, and `viewer_decide.mjs` passes on the views the Go `DecideCheck` writes.
- [x] The `--views` cases of `scripts/check.sh` with an architecture file that cannot be read, is not UTF-8, is malformed JSON or is not a valid architecture file give the same exit code from both cores.

## Hierarchy

- **Parent:** [[FR-071-ship-the-scanner-core-as-one-go-binary]]
- **Children:** none.
