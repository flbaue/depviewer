# Go support

Source: chat between the maintainer and Claude Code on 2026-12-09. The maintainer asked for a
capture of "new language: go support" and then asked the agent to write this file as the source,
requesting Go support for depviewer.

## Request

depviewer should analyse Go code bases, as it analyses Java, Kotlin, TypeScript/JavaScript and
Dart today. A user points depviewer at a Go project and sees its modules, packages, files, types
and members, and the dependencies between them, in the viewer, and can run `check` and `query` on
the model like for any other language.

[FR-053](../wiki/functional-requirements/FR-053-analyse-go.md) (from GitHub issue 14) already
asks for this and says it "needs its own spec". This request asks for that spec: the child
requirements of FR-053, following "Adding a language" in `AGENTS.md`.

## What the spec has to settle

- Toolchain: which tooling the extractor uses and which Go versions it supports.
- Discovery: how the core finds Go modules (`go.mod`, `go.work`) and names them.
- Model mapping: modules, packages, files, types, functions, methods and fields.
- Dependency rules: which Go constructs become edges, and of which kind.
- Exactness, test files, externals and what stays out of scope.
- Safety: what a scan without `--trust-project` may run.
- Fixture expectations for `test/fixture-go/`.

## Decisions in the grilling

The agent asked one question at a time, each with a recommended answer. The maintainer took every
recommendation.

1. Toolchain: an extractor in Go on `golang.org/x/tools/go/packages` and `go/types`, shipped as
   source with `x/tools` vendored, and compiled with the user's `go`. It supports the last two Go
   releases. No pinned download of Go.
2. Safety: without `--trust-project` the extractor sets `GOTOOLCHAIN=local`, `CGO_ENABLED=0`,
   `GOPROXY=off` and `GOFLAGS=-mod=readonly` and never runs `go generate`. A module neither cached
   nor vendored still scans: its imports become externals by import path, with one hint per module
   to run `go mod download`. Files with `import "C"` drop out with one note per module. With
   `--trust-project` the user's environment applies.
3. Modules: every `go.mod` folder is one module named by its full module path. A nested `go.mod`
   belongs to its own module. All modules that use the same `go` load in one run; an existing
   `go.work` is respected. `vendor/`, `testdata/` and folders starting with `_` or `.` are skipped.
   Packages follow folders (`sep: "/"`), relative to the module root.
4. Declarations: struct and other defined types `class`, interfaces `interface`, `type A = B`
   `typealias`, functions and methods `method`, fields and package-level `var`/`const` `field`.
   Methods are children of their receiver type; a method in another file than its type is a
   top-level `method` of its own file named `T.M`. Functions, vars and consts are children of
   their file. Exported names `+`, unexported `~`. Qualified names `<import path>.T`,
   `<import path>.T.M`. Type parameters give no node.
5. Edges: embedding `extends`; no `implements` edges, as Go satisfies interfaces implicitly; calls
   `call` (through an interface to the interface method, a promoted method to its declaring type);
   composite literals and `new(T)` `new` to the type; field and package-level variable or constant
   reads and writes `access`; everything else `uses`. Imports, `_` and locals give no edge.
   Externals are named by import path with the top-level name; an unresolved `pkg.Name` is still
   an external and counts as an error.
6. Files: every `.go` file; `_test.go` flagged as test; external test packages sit in the folder's
   package. Loaded with `GOOS=linux GOARCH=amd64` unless the user set them; tags from `GOFLAGS`
   apply; excluded files are left out with one note per module. Generated code is included. A file
   that does not parse is skipped with a note; type errors count in `errors`.
7. Fixture `test/fixture-go/`: two modules in a `go.work`, a cycle between two types of one package
   (Go forbids package cycles), a vendored module, a missing module, and one case per rule above.

Closing round, all recommendations taken: FR-053 stays `Could` in m7. The supported range has only
a lower bound, the older of the two latest Go releases when `x/tools` was last bumped. The spec
is FR-053 plus four child requirements, an external interface, a planned building block and a
planned deployment node. The core builds the extractor once per Go version into the user cache
behind a done marker, with `GOTOOLCHAIN=local`, `GOFLAGS=-mod=vendor` and `GOPROXY=off`;
`--describe` only checks `go version`.
