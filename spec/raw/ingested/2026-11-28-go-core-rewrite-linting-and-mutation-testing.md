# Chat: the Go core rewrite with linting and mutation testing

Chat between the maintainer and Claude Code on 2026-11-28, written down by the agent at the maintainer's request. The maintainer's statements and answers are quoted or restated faithfully; recommendations are the agent's.

## Starting request (maintainer)

"I want to add mutation testing to ensure unit test quality. Also I want to apply some code metrics like cyclomatic complexity (max 10)"

Agent: the Java core has 231 methods, 52 of them above complexity 10 (highest: `DepScan.check` 97, `KotlinScanner.refs` 63, `KotlinScanner.ktLex` 62, counted with a javac Trees API script). DR-002 replaces the Java core with Go, so tooling built for it now is mostly thrown away.

Maintainer: "When will we do the go rewrite?"

Agent: the wiki has no date. DR-002's precondition (the jvm extractor exists) is met, BB-016 is `state: target`, and no functional requirement exists to select. Offered: (1) capture the Go rewrite first, with the quality rules met by the Go core from its first commit, or (2) enforce the rules on the Java core now with a baseline.

Maintainer: "Option 1: capture the Go rewrite first"

## Grilling round (maintainer's answers to the agent's recommendations)

- Q1, b: a feature with child requirements, sliced by command: (1) scan, (2) views and the architecture file, (3) `check`, (4) the binary embeds `viewer.html` and the jvm extractor jar and replaces the Java core, (5) CI builds release binaries for six platforms.
- Q2, a: parity first, switch last. The Go core grows beside the Java core; `check.sh` runs both and fails on any JSON difference, ignoring `generated` and `analysis`. Users keep the Java core until slice 4, which deletes it. The code the jvm extractor shares with the core (`Model`, `Json`, parts of `DepScan` and `Toolchain`) moves into the extractor in slice 4.
- Q3, b: the parity check covers the four fixtures, `fixture-architecture.json` for `check`, and depviewer's own source.
- Q4, a: the Go core has unit tests with Go's `testing` package only, run by `go test` in `check.sh` and CI; mutation testing runs against them.
- Q5: maintainer: "Maybe we should consider a standard go Linter with cyclomatic complexity. I don't know which is the most standard option there, please recommend". Agent recommended golangci-lint. Answer a: golangci-lint v2 at an exact pinned version, default linters plus `gocyclo` with `min-complexity: 10`, no `//nolint` for gocyclo; `check.sh` skips it with a note when it is not installed, CI never skips.
- Q6, a: gremlins at an exact pinned version, in `scripts/mutation.sh` and a separate CI job on every PR, failing below 80 % efficacy on the whole Go core.
- Q7, b: the rules cover the Go core now; the jvm extractor, the TypeScript and Dart extractors and the viewer are parked as a follow-up.

## Closing round

- Q1: priority `Should` for the feature and its children.
- Q2, b: `./depviewer` stays for contributors in a clone: it runs `go build` into `build/` when a Go file changed, then runs the binary. Users download the binary. Slice 4 is renamed "Replace the Java core with the binary".
- Q3, a: a pushed tag `vX.Y.Z` publishes a GitHub Release with the six binaries and a `SHA256SUMS` file; `depviewer --version` prints the tag.
- Q4: the parked follow-up stays a note on the two quality requirements, no issue.
