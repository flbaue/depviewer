# Scripts, CI and the GitHub Action

This file is for AI agents and extends the [AGENTS.md](../AGENTS.md) at the root, whose workflow,
rules and invariants still apply. Paths in code spans are relative to the repository root unless a list names the files of one folder; links are relative to this file.

- `scripts/build.sh`: builds `build/depviewer.jar` and `build/depviewer`, a release build for this machine ([FR-108](../spec/wiki/functional-requirements/FR-108-build-depviewer-from-a-clone-like-a-release.md)). Without a JDK it builds with the tag `nojvm` and no jar; It runs `scripts/kotlin-plugin.sh`, which builds the Kotlin part of the jvm extractor against three pinned Kotlin compilers, downloaded into `build/tools` ([FR-052](../spec/wiki/functional-requirements/FR-052-analyse-kotlin-with-the-kotlin-compiler.md)); without the network a binary skips Kotlin code. `--embed` builds only what `scripts/build-binaries.sh` embeds besides `viewer/` and `extractors/`, and fails without a JDK or those compilers.
- `scripts/check.sh`: **The** check. Run it before you say you are done. `scripts/check.sh <step>...` runs only the named steps, `--list` shows them. `--steps <part>` prints the steps of a part, `kotlin`, `output` or `rest`. CI runs these parts at the same time, and a step in neither of the first two lists is in `rest`. Each step is a function `step_<name>` in `scripts/check/*.sh`; `precision.sh` pins the Kotlin compiler, Lombok and the oldest supported TypeScript, which only the tests use, with their SHA-256 (`kotlin_exact.sh` more Kotlin compilers, `kotlin_java.sh` the one a build with Gradle or Maven uses) and downloads them into `build/tools`; `needs.sh` builds what several steps need (the fixture models, the views of the UI scenarios) once per run, so that every step also runs alone. Start depviewer through `dvenv`, which keeps Go off the network, off other toolchains and off cgo unless a case sets them, and names the Kotlin compiler that scans use.
- `scripts/mutation.sh`, `.gremlins.yaml`, `.golangci.yml`: Mutation testing of the Go core with gremlins, pinned in the script and CI, at least 80 % efficacy and mutant coverage, set in `.gremlins.yaml` because gremlins ignores them as options ([QR-012](../spec/wiki/quality-requirements/QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants.md)); slow, so CI runs it in a job of its own. The golangci-lint configuration: default linters and `gocyclo` at most 10 ([QR-011](../spec/wiki/quality-requirements/QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10.md)), for tests too.
- `action.yml`: The GitHub Action ([FR-079](../spec/wiki/functional-requirements/FR-079-run-the-check-in-a-github-action.md)), a composite action at the repository root: `action.sh install` downloads the release binary for the runner and checks it against `SHA256SUMS`, `check` runs `check --format sarif` with the inputs, the upload uses `github/codeql-action/upload-sarif`, and `result` lists the gaps of the scan and the violations (as workflow-command annotations without the upload) and fails like `check`. `check` sets the output `skipped`, and a report of a scan that skipped code is not uploaded ([FR-145](../spec/wiki/functional-requirements/FR-145-report-the-gaps-of-a-scan-in-check.md)). The scan's messages and the list of violations are printed between `::stop-commands::` and a random token, and the annotations escape their values, so a name from the scanned code cannot start a workflow command (problem matchers of other steps still read the log, see `docs/code-review.md`). The `action` step of `check.sh` runs the script on a Git copy of the fixture; `.github/workflows/action.yml` runs `uses: ./` on one runner OS. `check.yml` calls it for Linux and Windows, and `macos.yml` for macOS.
- `.github/workflows/release.yml`: A tag `vX.Y.Z` builds and publishes the release, then the job `tap` pushes the formula with `scripts/tap.sh`, then `brew` installs it ([FR-076](../spec/wiki/functional-requirements/FR-076-build-release-binaries-for-six-platforms.md)). Only `tap` has the token of the tap. Give that job no other work: no build, no install, no other action after the push ([ISS-214](../spec/wiki/issues/ISS-214-homebrew-tap-token-compromise-supply-chain.md)). `test/checks/release_workflow.py` checks this in the step `wiki`. The token is the secret `HOMEBREW_TAP_TOKEN` of the environment `homebrew-tap`, whose deployment rule allows only tags `v*`. It is a fine-grained token with write access to the contents of `flbaue/homebrew-depviewer`. A release after its expiry date fails in `tap` until the maintainer stores a new one.
- `scripts/screenshots.sh`: Regenerates `docs/screenshot-{light,dark}.png` for the README. Run it after visible UI changes and look at the result.

## What `check.sh` checks, and CI

It fails without Go, or outside a Git clone. On macOS, when the `java` on the `PATH` is the stub
`/usr/bin/java`, with which the scans hang, it puts the JDK `/usr/libexec/java_home` names first on the
`PATH`, and stops when that is older than 17. It takes the JDK from the `java.home` that the `java` on
the `PATH` reports, so a version manager's shim (jenv, asdf) works too. A harness that kills long
commands can run it step by step. It compiles the jvm extractor with `-Xlint:all -Werror`, vets, builds, tests
and lints the Go core (golangci-lint only at the pinned version), checks that `scripts/build.sh` builds a binary that
scans outside the clone, with and without a JDK, builds the release binary for this machine and scans the fixtures
with it outside the clone, scans the fixture, checks the model, checks the
generated HTML, syntax-checks the viewer script (if `node` exists) and loads the generated viewer in
headless Chrome to confirm it renders rows, arcs and the embedded view (if Chrome exists). CI
(`.github/workflows/check.yml`) runs everything on every push to `main`, with nothing skipped,
compiles the two sources `check.sh` compiles with `-Werror` also with JDK 25, whose javac lints more
than JDK 17's, and in more jobs builds the six release binaries, compares a Windows scan with a Linux one and runs the
GitHub Action of `action.yml` on a copy of the fixture, on Linux and Windows. The macOS run is a
workflow of its own, `.github/workflows/macos.yml`, because GitHub often assigns no macOS runner and
fails the job after 15 minutes. It runs on every push to `main`, by hand, and on a pull request that
changes a file listed under its `paths`. A macOS-only problem in other files shows only after the merge. On a
pull request, `scripts/ci-changes.sh` picks the jobs from the changed files: a change only to `spec/`
and `docs/roadmap.md`, which only `sizes` reads, runs just the steps `wiki` and `sizes`, the mutation tests run only for a change to the Go module or
its lint and mutation settings, and the binaries and the action only for a change outside `spec/`, `docs/`,
`test/ui/` and the top-level Markdown files. A change to the workflows or to that script runs every
job. The step `wiki` also runs `test/checks/wiki_links.py`, the tests of `spec/_system/scripts/`,
`metamodel-lint.py` (these two need PyYAML), and the classifier's self-test. Delivery drift
(`delivery.py`) stays with the manual inspect run. A new push to a pull request cancels the run
of the commit before it. Runs of `check.yml` on `main` are never cancelled. A newer push to `main`
cancels the macOS run before it, because macOS runners are scarce.

## Agent verification

Run python3 -I scripts/check-report.py with optional step names to keep logs and JSON
under build/verification-*/. The exit code follows check.sh. Incomplete means a skip,
even on exit zero. DEPVIEWER_CHECK_STRICT=1 makes skips fail in full and wiki CI.
Eligibility is only a first filter. Check the actual environment, ignored inputs and
coverage as described in .agents/skills/depviewer-verify/SKILL.md before reuse.
Review log excerpts for private data before quoting them. Use scripts/compare-baseline.sh
with a stable project directory to compare committed scans.
