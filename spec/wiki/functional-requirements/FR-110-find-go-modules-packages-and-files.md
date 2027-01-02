---
id: FR-110
type: functional-requirement
title: "Find Go modules, packages and files"
status: accepted
created: 2026-12-09
updated: 2026-12-11
sources: ["[[SRC-056-chat-go-support]]"]
related: ["[[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-053-analyse-go]]"]
building-blocks: ["[[BB-017-go-extractor]]", "[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 2
goal: []
delivery: implemented
delivery-checked: "2027-01-02T18:39:01+00:00"
---

# Find Go modules, packages and files

## Rationale

The model of a Go project should match what `go build` sees, and be the same on every machine.

## Requirement

Each folder with a `go.mod` is one [[DT-005-module|module]], named by its module path (`example.com/tool/v2`). A folder with its own `go.mod` belongs to that module, not the enclosing one. Inside a Go module, `vendor/`, `testdata/` and folders and files whose names start with `_` or `.` hold no Go files of the model, as `go build` ignores them. Discovery of the other languages does not change.

Packages follow folders (`sep: "/"`), relative to the module root, which is the root package. The `package` clause is ignored where it differs from the folder name. Selectors ([[FR-027-select-code-by-patterns]]) split package names at `/` and module names at `.`, so `module:github.com/acme/*` selects `github.com/acme/shop` and `github.com/acme/shop/v2` alike.

Every other `.go` file is scanned. `_test.go` files carry the test flag, and an external test package (`package foo_test`) sits in its folder's package. Build constraints are evaluated for `GOOS=linux GOARCH=amd64` unless the user set `GOOS` or `GOARCH`. Build tags from the user's `GOFLAGS` apply. Excluded files are left out with one note per module. Generated code is included. A file that does not parse is skipped with a note and never fails the module. Type errors count in `errors`, each once.

## Acceptance criteria

- [ ] The fixture's modules are named by their full module paths, and the nested module is not part of the enclosing one.
- [ ] The fixture's `//go:build windows` file is missing from the model on Linux, macOS and Windows, with one note for its module.
- [ ] The files of the external test package carry the test flag and sit in their folder's package.
- [ ] A file with a syntax error is skipped with a note, and the rest of its package is in the model.
- [ ] The fixture's `.go` files in `testdata/` and in a `_`-folder are missing from the model.
- [ ] With `GOOS=windows` set, the `//go:build windows` file is in the model.

## Hierarchy

- **Parent:** [[FR-053-analyse-go]]
- **Children:** none.
