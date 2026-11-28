# Chat: review decisions on the Go core rewrite capture

Continuation of the chat of SRC-037 between the maintainer and Claude Code on 2026-11-28, written down by the agent at the maintainer's request. Two reviews in fresh agent sessions checked the capture. The maintainer's answers are restated faithfully; recommendations are the agent's. The maintainer merged the capture PR by accident and asked to "keep on fixing and open a new" one.

## First review round

Maintainer: "all as recommended", to:

1. The Go core has no JVM of its own: the Java candidates are `DEPVIEWER_JAVA` and the `java` on the `PATH`; heap and stack options for the jvm extractor come from a new `DEPVIEWER_JAVA_OPTS`; a test-only `DEPVIEWER_JVM_EXTRACTOR=<jar>` replaces the stand-in extractor in `check.sh`. FR-010 and BB-011 get one sentence each.
2. Swap slices 4 and 5: release binaries come before the switch, so users never lack a supported depviewer.
3. `./depviewer` rebuilds the jar when `src/depviewer/` changed (replaced in the second round, answer 3).
4. `SelectorCheck`, `AssignCheck` and `DecideCheck` are ported to Go tests in slice 2; the Go `DecideCheck` writes the views `viewer_decide.mjs` reads.
5. The parity check ignores only `generated`, not `analysis`.
6. QR-012 also requires mutant coverage of at least 80 %.
7. golangci-lint and gremlins are pinned in the CI workflow and the scripts, never in the core's `go.mod`.

Maintainer confirmed that FR-010's delivered meaning did not change ("Confirmed").

## Second review round

Maintainer: "ASK me and recommend". Answers, each the recommended option:

1. The binary embeds the TypeScript and Dart extractors with their lock files, unpacks them on first use into `<user cache>/depviewer/<version>/` and installs their pinned dependencies there once. The binary, outside a clone, scans `test/fixture-ts` and `test/fixture-dart`.
2. Before slice 4 the Go core finds the jvm extractor classes in `build/`, `viewer.html` and `extractors/` through `DEPVIEWER_HOME`, like the Java core. From slice 4 the embedded files are the default and `DEPVIEWER_HOME` overrides them.
3. `./depviewer` sets `DEPVIEWER_HOME` to the clone, compiles `src/depviewer` to classes as today and runs `go build` only when a Go file changed. No jar is built in a clone.
4. CON-013 binds all Go code from its first commit. `check.sh` skips the Go steps with a note when Go is missing; CI never skips.
5. Baselines: the Go core accepts baselines the Java core wrote, `--update-baseline` writes byte-identical files from both cores, and `check --out` gives the same HTML apart from `generated`.
6. The sentences on FR-010 and BB-011 stay.
7. The review rounds are written down as a second chat source.
8. `depviewer --version` without a release tag prints `dev`, plus the commit if known, e.g. `dev (aa655d9)`.
