# Adding a language

This file is for anyone who adds a language to depviewer, which means writing an extractor here. It
extends the [AGENTS.md](../AGENTS.md) at the root, whose workflow, rules and invariants still apply.
Paths in code spans are relative to the repository root.

Read the accepted decision [DR-001](../spec/wiki/decisions/DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract.md),
[CC-009](../spec/wiki/crosscutting-concepts/CC-009-fragment-format.md) (fragment format) and
[CC-002](../spec/wiki/crosscutting-concepts/CC-002-extractor-contract.md) (contract) first (every language is an extractor, run once per scan and chosen
toolchain, using the user's toolchain first; Java and Kotlin, TypeScript, Dart and Go already are), then follow the [workflow](../AGENTS.md#workflow-spec-first-then-test-driven):

1. Requirements in `spec/` (from a source in `spec/raw/`, with `capture`, then `implement` once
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
   fixture with the release binary on Linux, macOS and Windows (the `action` job). A behaviour that
   needs the network gets a case behind `DEPVIEWER_CHECK_NETWORK=1`, which CI sets. Watch the
   checks fail.
3. Extractor in `extractors/<language>/`, written against the language's official tooling, with
   pinned dependencies, speaking the contract: `--describe`, the request file, the fragment with
   `contract: 1`. Discovery, toolchain candidates and the extractor command go into the core
   (`internal/discover`, `internal/toolchain`). File lists and test flags are computed in the core
   and passed to the extractor.
   `check.sh` runs `test/checks/contract.py` on every run; add the language's fixture to that step.
   Toolchain versions come as `1.26`, `1.26.0`, `1.26rc2` and from wrappers that report one version
   and run another: test the version compare with each form, and with a fake toolchain in `check.sh`.
   A program the core starts needs `.exe` on Windows. An extractor that crashes loses every module
   of its language while the scan exits 0, so `check` looks clean: never let one bad file stop it.
4. Wire the language into the places that list languages by hand: `moduleDirs` in
   `internal/cli/review.go` (SARIF paths and `--changed`), the options `extract` in
   `internal/cli/scan.go` passes (`trust`), the markers and selectors in `internal/cli/help.go`, the
   file badge in `viewer/10-page.html` (a colour in all three `:root` blocks) and `fileLang()` in
   `viewer/30-analysis.js` with `test/checks/viewer_contrast.py`, the header label `LANG_LABEL` in
   `viewer/20-data.js`, `language()` in `internal/arch/graph.go` (rules take `exact` from it), the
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
