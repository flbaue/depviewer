---
id: FR-112
type: functional-requirement
title: "Derive Go dependencies from the type checker"
status: review
created: 2026-12-09
updated: 2026-12-22
sources: ["[[SRC-056-chat-go-support]]"]
related: ["[[FR-104-follow-calls-on-interfaces-to-their-implementations]]", "[[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]", "[[ISS-031-shared-go-declarations-can-hide-dependencies-of-later-variab]]", "[[ISS-033-how-should-checks-report-incomplete-go-coverage]]", "[[ISS-035-should-external-packages-have-distinct-identities-by-ecosyst]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-053-analyse-go]]"]
building-blocks: ["[[BB-017-go-extractor]]"]
priority: Could
lane: backbone
order: 4
goal: []
delivery: implemented
delivery-checked: "2027-01-02T18:39:01+00:00"
---

# Derive Go dependencies from the type checker

## Rationale

`go/types` resolves every identifier, so Go dependencies are exact.

## Requirement

Every identifier `go/types` resolves gives an edge from the innermost declaring element to the declaration.

Edge kinds: embedding a type in a struct or an interface is `extends`, from the struct or interface type. Calls are `call`: a call through an interface goes to the interface method, a promoted method to that method on the embedded type that declares it. Composite literals (`T{}`, `&T{}`) and `new(T)` are `new` to the type. Reading or writing a field or a package-level variable or constant is `access`. Everything else, such as types in signatures, conversions and type arguments, is `uses`. Imports, local variables, predeclared identifiers (`int`, `error`, `any`, `len`, `nil`), package names (the `http` in `http.Get`) and type parameters give no edge. A type named in a constraint gives `uses`.

Go satisfies interfaces implicitly, so there are no `implements` edges, and [[FR-104-follow-calls-on-interfaces-to-their-implementations]] does not cover Go yet. A `var _ = …` gives no node. Its references give `uses` edges from its file, so `var _ I = (*T)(nil)` shows that the file needs `I` and `T`. The type that several variables or struct fields share counts for each of them. In `var a, b = f()` the one call counts for the file. As imports give no edge, a side-effect import such as `import _ "github.com/lib/pq"` is not in the model.

Other packages, from the standard library or other modules, give an external package named by its import path (`net/http`, `github.com/google/uuid`) with the top-level name. An unresolved `pkg.Name` ([[FR-109-load-go-modules-as-the-user-s-environment-says]]) still gives that external and counts as one error, the one `go/types` reports.

> [!note] External keys carry no language. In a repository with Go and Node code, Go's `os` and Node's `os` are one external package ([[CON-006-persisted-view-keys-keep-their-meaning]]).

## Acceptance criteria

- [ ] Struct embedding gives an `extends` edge to the embedded type.
- [ ] A call through an interface gives a `call` edge to the interface method, and the model has no `implements` edge.
- [ ] `&T{}` gives a `new` edge to `T`.
- [ ] Reading a package-level variable of another package gives an `access` edge to it.
- [ ] The vendored module gives an external named by its import path, and `net/http` an external `net/http`.
- [ ] An import, a local variable, `error` and a type parameter give no edge.
- [ ] `var _ I = (*T)(nil)` gives `uses` edges from its file to `I` and `T`.
- [ ] In `var a, b *T` both variables depend on `T`, and `var a, b = f()` gives one `call` edge, from the file.

## Hierarchy

- **Parent:** [[FR-053-analyse-go]]
- **Children:** none.
