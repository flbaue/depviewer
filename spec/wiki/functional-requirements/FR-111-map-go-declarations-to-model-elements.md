---
id: FR-111
type: functional-requirement
title: "Map Go declarations to model elements"
status: review
created: 2026-12-09
updated: 2026-12-22
sources: ["[[SRC-056-chat-go-support]]"]
related: ["[[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]", "[[ISS-037-go-methods-in-separate-files-can-escape-type-cycle-checks]]", "[[ISS-031-shared-go-declarations-can-hide-dependencies-of-later-variab]]", "[[ISS-032-go-init-functions-in-one-file-can-share-a-fingerprint]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-053-analyse-go]]"]
building-blocks: ["[[BB-017-go-extractor]]"]
priority: Could
lane: backbone
order: 3
goal: []
delivery: implemented
delivery-checked: "2027-01-02T18:39:01+00:00"
---

# Map Go declarations to model elements

## Rationale

Go code must fit the same tree as the other languages.

## Requirement

| Go | Kind |
|---|---|
| `type T struct`, other defined types (`type Celsius float64`, `type Handler func()`) | `class` |
| `type I interface` | `interface` |
| `type A = B` | `typealias` |
| functions, methods, interface methods | `method` |
| struct fields (an embedded field is named by its type), package-level `var` and `const` | `field` |

Methods are children of their receiver type. A method declared in another file than its type is a top-level `method` of its own file, named `T.M`, so its line stays in its file ([[CC-002-extractor-contract]]). At `level: type` the rule `no-cycles` counts it for its type all the same. Functions and package-level `var` and `const` are children of their file. Every `init` is kept, and they share one `q`, which is no key. All `init` functions of a file are one source for a baseline: accepting a violation of one accepts the same dependency of another. An embedded field's only edge is the `extends` edge of its struct type ([[FR-112-derive-go-dependencies-from-the-type-checker]]). Embedded interfaces and type parameters give no node.

Exported names are `+`, unexported names `~`. Qualified names are `<import path>.T`, `<import path>.T.M` and `<import path>.F`. An external test package uses its own path, `<import path>_test`.

## Acceptance criteria

- [ ] `test/checks/go.py` finds the fixture's struct, interface, alias, embedded field and interface method with these kinds.
- [ ] The fixture's method declared in another file than its type is a top-level `method` `T.M` of that file.
- [ ] A cycle of two types that runs through such a method is reported by `no-cycles` with `level: type`.
- [ ] An exported type is `+` with `q` `<import path>.T`, and an unexported function is `~`.

## Hierarchy

- **Parent:** [[FR-053-analyse-go]]
- **Children:** none.
