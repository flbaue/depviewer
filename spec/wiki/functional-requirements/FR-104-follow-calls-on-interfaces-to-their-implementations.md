---
id: FR-104
type: functional-requirement
title: "Follow calls on interfaces to their implementations"
status: draft
created: 2026-12-06
updated: 2026-12-09
sources: ["[[SRC-051-chat-dependencies-between-maven-modules]]", "[[SRC-056-chat-go-support]]"]
related: ["[[CTX-001-depviewer-context]]", "[[FR-112-derive-go-dependencies-from-the-type-checker]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-088-explore-and-share-the-picture-beyond-the-tree]]"]
building-blocks: ["[[BB-013-viewer]]", "[[BB-014-query-commands]]"]
priority: Could
release: m8-explore-and-share
lane: backbone
order: 7
goal: []
delivery:
delivery-checked:
---

# Follow calls on interfaces to their implementations

## Rationale

A call on an interface has no edge to its implementations, which is right for the static structure. To see who is affected when an implementation changes, users need the runtime view as well.

## Requirement

A toggle in the viewer, off by default, adds a dashed arc from a call on an interface method to each implementation in the model. `query dependents` and `query path` take an option for the same. `check` never counts these arcs.

## Acceptance criteria

- [ ] In a Maven fixture where `app` calls `Repo.find` and `impl` implements it, the toggle shows a dashed arc from `app` to `impl`, and `check` reports the same as without it.

## Hierarchy

- **Parent:** [[FR-088-explore-and-share-the-picture-beyond-the-tree]]
- **Children:** none.

> [!note] Go
> Go has no `implements` edges ([[FR-112-derive-go-dependencies-from-the-type-checker]]), so this requirement does not cover Go. Finding Go implementations, for example with `types.Implements`, needs its own requirement.
