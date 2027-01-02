# Adding a language

This file is for anyone who adds a language to depviewer, which means writing an extractor here. It
extends the [AGENTS.md](../AGENTS.md) at the root, whose workflow, rules and invariants still apply.
Paths in code spans are relative to the repository root.

Read the accepted decision [DR-001](../spec/wiki/decisions/DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract.md),
[CC-009](../spec/wiki/crosscutting-concepts/CC-009-fragment-format.md) (fragment format) and
[CC-002](../spec/wiki/crosscutting-concepts/CC-002-extractor-contract.md) (contract) first (every language is an extractor, run once per scan and chosen
toolchain, using the user's toolchain first; Java and Kotlin, TypeScript, Dart and Go already are), then follow the
[workflow](../AGENTS.md#choose-the-workflow) and the [delivery rules](../AGENTS.md#delivery-rules):

1. Requirements in `spec/` (from a source in `spec/raw/`, with `sys42-capture`, then `sys42-implement` once
   the maintainer selects a child): refine the language's FR (e.g. [FR-053](../spec/wiki/functional-requirements/FR-053-analyse-go.md))
   into child requirements for toolchain, sources, model mapping, dependency rules and fixture
   expectations, as [FR-006](../spec/wiki/functional-requirements/FR-006-analyse-dart-with-the-dart-analyzer.md) does for Dart.
   Grill for odd inputs, and give each a criterion: the language's versions of two modules with one
   name, generated code (Go's `//line`), a folder other languages skip as build output, files that
   do not parse or disagree (two package clauses in one folder), a dependency that is missing or
   only a typo, a toolchain switch or download, and pre-release toolchains. The Go reviews found
   most of their bugs in such inputs, which the first fixture did not have.
2. Fixture `test/fixture-<language>/` and `test/checks/<language>.py`; add both to
   `scripts/check.sh` as a step: an entry in its `STEPS`, a function `step_<language>` in
   `scripts/check/` (skip with a note when the toolchain is missing) and a `need_<language>` in
   `needs.sh` for the scan that other steps (`contract`, `release`, `browser`) use; `browser`
   renders the fixture and finds its file badge. Add the toolchain to the CI workflow, and scan the
   fixture with the release binary on Linux, macOS and Windows (`.github/workflows/action.yml`; start
   the workflow `macos` by hand, as a pull request rarely runs it). A behaviour that
   needs the network gets a case behind `DEPVIEWER_CHECK_NETWORK=1`, which CI sets. Watch the
   checks fail.
3. Extractor in `extractors/<language>/`, written against the language's official tooling, with
   pinned dependencies, speaking the contract: `--describe`, the request file, the fragment with
   `contract: 1`. Count the toolchain's errors in `errors`; an extractor that writes `languages` also
   gives each entry its own ([FR-119](../spec/wiki/functional-requirements/FR-119-count-errors-per-language-and-mark-incomplete-languages.md)). List a module you leave out in `skipped` with a reason
   without local paths, and say why there are errors in `causes`: a code of `internal/toolchain/causes.go` per module,
   a new one with a row in `docs/incomplete-results.md` and a case in the step `causes`
   ([FR-148](../spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md)). Errors that follow from a failed import count towards the import's cause. Also name a file's language in `lang` when its extension does not say it. Discovery, toolchain candidates and the extractor command go into the core
   (`internal/discover`, `internal/toolchain`). File lists and test flags are computed in the core
   and passed to the extractor.
   `check.sh` runs `test/checks/contract.py` on every run; add the language's fixture to that step.
   A node kind that [CC-001](../spec/wiki/crosscutting-concepts/CC-001-the-model-as-the-contract-between-scanner-and-viewer.md)
   does not list raises `format`, because an older viewer refuses a model with a kind it does not know: add it there and
   to `LEVEL`, `KRANK` and `KIND_LABEL` in `viewer/20-data.js`.
   Toolchain versions come as `1.26`, `1.26.0`, `1.26rc2` and from wrappers that report one version
   and run another: test the version compare with each form, and with a fake toolchain in `check.sh`.
   A program the core starts needs `.exe` on Windows. An extractor that crashes loses every module
   of its language, and `check` then exits 2: never let one bad file stop it.
4. Wire the language into the places that list languages by hand: `moduleDirs` in
   `internal/cli/review.go` (SARIF paths and `--changed`), the options `extract` in
   `internal/cli/scan.go` passes, the markers and selectors in `internal/cli/help.go`, the
   file badge in `viewer/10-page.html` (a colour in all three `:root` blocks) and `LANG_ICON` in
   `viewer/32-rows.js` with `test/checks/viewer_contrast.py`, the header label `LANG_LABEL` in
   `viewer/20-data.js`, `LanguageOf()` in `internal/model/format.go` and `langOf()` in
   `viewer/20-data.js` (the language of a file by its name), `ecosystem()` in
   `internal/toolchain/toolchain.go`, `knownLimits` in `internal/arch/gaps.go` with a case in the step
   `gaps` (the kinds of dependency the extractor never records), the
   selectors on the fixture model in `TestSelectorCheckFixture`, and the language lists of
   `README.md`, `docs/quick-start.md`, `docs/usage.md`, `docs/languages.md`, `docs/agents.md`,
   `docs/roadmap.md`, FR-002, FR-068 (file badges), BB-016, BB-006, CC-001, CC-002, CC-009, CTX-001,
   DT-019 and DT-024, and the tensions of QR-011 and QR-012.
5. Read the extractor's full output on the fixture for wrong dependencies the checks do not
   cover, and compare a Java-only project against the previous version (must be identical).
6. Run the fresh-session review (rule 5) once the first version works, not only at the end. The
   tests of whoever wrote the extractor share their blind spots: the ten reviews of Go found 3 to 10
   real bugs each while every check passed, most in odd inputs such as `//line` files,
   `GO111MODULE=off`, a `go.work` that does not load or a module two `go.work` files list.

When the API of a toolchain library is new to you, read its installed sources (e.g. in the pub
cache or `node_modules`) instead of writing from memory - the Dart analyzer API in particular
changes between major versions.

## The extractors

- `extractors/jvm/`: the jvm extractor for Java and Kotlin, see [jvm/AGENTS.md](jvm/AGENTS.md).
- `extractors/typescript/`: TypeScript/JavaScript extractor, `extract.mjs` on the TypeScript compiler API (Node). Pinned in `package-lock.json`.
- `extractors/dart/`: Dart extractor, `bin/extract.dart` on `package:analyzer`. Pinned in `pubspec.yaml`/`pubspec.lock`.
- `extractors/go/`: Go extractor ([BB-017](../spec/wiki/building-blocks/BB-017-go-extractor.md)): `extract.go` on `golang.org/x/tools/go/packages` and `go/types`, `x/tools` vendored; `load.go` loads the modules a `go.work` lists in one `go/packages` load and every other module alone, in the user's environment with `-mod` as the last flag; `work.go` copies a `go.work` to a temporary folder for the load, because Go writes `go.work.sum` even with `-mod=readonly`; `model.go` maps declarations to nodes, `edges.go` uses to edges and `errors.go` counts each error once; objects are keyed by the place they are declared, so fields of the same name in two structs stay apart. `describe.go` (standard library only, `//go:build ignore`) is the `--describe`, run with `go run` in an empty folder, so an older go can say which version it is. The core compiles the extractor with the chosen `go` once per extractor version, source hash and Go version into `<user cache>/depviewer/go/<extractor>-<go>-<hash>/`, behind a done marker, with `GOTOOLCHAIN=local GOWORK=off GOFLAGS=-mod=vendor GOPROXY=off`, and starts it with the `bin` folder of that go's `GOROOT` first on the `PATH`. Pinned in `go.mod`/`go.sum` + `vendor/`. `go:embed` takes no other module, so `scripts/build.sh` copies it to `build/_go-extractor/` with `go.mod` as `go.mod.embed`, the release build embeds that copy, and the bundle writes `go.mod.embed` back as `go.mod`.
