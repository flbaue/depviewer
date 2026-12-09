---
id: FR-112
type: functional-requirement
title: "Derive Go dependencies from the type checker"
status: draft
created: 2026-12-09
updated: 2026-12-09
sources: ["[[SRC-055-chat-go-support]]"]
related: []
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-053-analyse-go]]"]
building-blocks: ["[[BB-017-go-extractor]]"]
priority: Could
release: m7-more-languages
lane: backbone
order: 4
goal: []
delivery:
delivery-checked:
---

# Derive Go dependencies from the type checker

## Rationale

`go/types` resolves every identifier, so Go dependencies are exact.

## Requirement

Every identifier `go/types` resolves gives an edge from the innermost declaring element to the declaration.

Edge kinds: embedding a type in a struct or an interface is `extends`. Calls are `call`: a call through an interface goes to the interface method, a promoted method to the type that declares it. Composite literals (`T{}`, `&T{}`) and `new(T)` are `new` to the type. Reading or writing a field or a package-level variable or constant is `access`. Everything else, such as types in signatures, conversions and type arguments, is `uses`. Imports, `_` and local variables give no edge.

Go satisfies interfaces implicitly, so there are no `implements` edges. An assertion like `var _ I = (*T)(nil)` gives a `uses` edge.

Other packages, from the standard library or other modules, give an external package named by its import path (`net/http`, `github.com/google/uuid`) with the top-level name. An unresolved `pkg.Name` ([[FR-109-load-go-modules-without-running-the-projects-code]]) still gives that external and counts as an error.

## Acceptance criteria

- [ ] Struct embedding gives an `extends` edge to the embedded type.
- [ ] A call through an interface gives a `call` edge to the interface method, and the model has no `implements` edge.
- [ ] `&T{}` gives a `new` edge to `T`.
- [ ] The vendored module gives an external named by its import path.

## Hierarchy

- **Parent:** [[FR-053-analyse-go]]
- **Children:** none.
