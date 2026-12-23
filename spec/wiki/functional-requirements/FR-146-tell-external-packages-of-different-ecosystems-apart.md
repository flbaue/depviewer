---
id: FR-146
type: functional-requirement
title: Tell external packages of different ecosystems apart
status: draft
created: 2026-12-22
updated: 2026-12-23
sources: ["[[SRC-068-chat-external-packages-by-ecosystem]]"]
related: ["[[ISS-035-should-external-packages-have-distinct-identities-by-ecosyst]]", "[[DT-006-external]]", "[[CON-006-persisted-view-keys-keep-their-meaning]]", "[[ISS-066-the-model-has-no-format-version-and-no-explicit-keys]]", "[[FR-160-write-the-model-in-one-versioned-format]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Could
lane: backbone
order:
goal: ["[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]"]
delivery:
delivery-checked:
---

# Tell external packages of different ecosystems apart

## Rationale

Go and Node both have a package `os`. In a project with both languages they are one external package today, so a rule cannot restrict one without the other ([[ISS-035-should-external-packages-have-distinct-identities-by-ecosyst]]).

## Requirement

Each [[DT-006-external]] package and type belongs to one ecosystem: `jvm` for Java and Kotlin, `npm` for TypeScript and JavaScript with Node's own modules, `go` or `dart`. Two ecosystems with the same package name give two elements. The model already carries the ecosystem ([[FR-160-write-the-model-in-one-versioned-format]]).

- **Selectors** ([[FR-027-select-code-by-patterns]]): `ext:os@go` selects the package of one ecosystem, `ext:os` those of all. Only `@` and a known ecosystem at the end count as the suffix, so `ext:@angular/core` keeps its meaning and `ext:@angular/core@npm` works.
- **Keys** ([[DT-012-persisted-view-key]]): new keys carry the suffix, `XP:os@go` and `XT:os.File@go`. A key without it, from an earlier version, stands for every ecosystem.
- **Fingerprints** ([[DT-018-fingerprint]]) leave the ecosystem out, so a baseline stays valid ([[CON-006-persisted-view-keys-keep-their-meaning]]).
- **Viewer:** where a project uses one package name from several ecosystems, the rows are named `os (go)` and `os (npm)`. All other rows look as before.

## Acceptance criteria

- [ ] In a project whose Go and TypeScript code both use `os`, a rule that forbids `ext:os@go` reports the Go code only, and one that forbids `ext:os` reports both.
- [ ] `ext:@angular/core` and `ext:@angular/core@npm` select the same package.
- [ ] A class in Java and one in Kotlin that use `java.util.List` depend on the same external type.
- [ ] An architecture file that assigns `XP:os` to a group assigns both packages. A baseline written before the change accepts the same violations after it.
- [ ] The viewer shows `os (go)` and `os (npm)` for that project, and `os` for a project with Go only.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
