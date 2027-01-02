---
id: FR-027
type: functional-requirement
title: Select code by patterns
status: review
created: 2026-11-27
updated: 2026-12-21
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]"]
related: ["[[ISS-028-selectors-cannot-name-npm-scoped-modules]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-025-declare-the-architecture-in-a-file]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Must
lane: backbone
order: 2
goal: []
delivery: implemented
delivery-checked: "2027-01-02T18:39:01+00:00"
---

# Select code by patterns

## Rationale

Assigning every package by hand does not scale and drifts as code is added.

## Requirement

A group's `match` lists [[DT-013-selector|selectors]] `<kind>:<glob>`: `module:`, `package:`, `path:`, `type:` with optional `@kind`, and `ext:`. Outside `type:`, `@` is a plain character, so `module:@acme/core` names an npm scoped module ([[ISS-028-selectors-cannot-name-npm-scoped-modules]]). `*` matches within one name segment, `**` across segments, the separator is `.` for names and `/` for paths. A leading `!` excludes what an earlier selector of the same group matched.

## Acceptance criteria

- [ ] `type:**Repository@interface` selects `OrderRepository` but not `InMemoryOrderRepository`.
- [ ] `package:com.example.domain.**` selects every package below `com.example.domain`.
- [ ] `module:@acme/core` selects the module `@acme/core` and not `xacme/core`, in `check`, in `query dependents` and in the viewer.

## Hierarchy

- **Parent:** [[FR-025-declare-the-architecture-in-a-file]]
- **Children:** none.
