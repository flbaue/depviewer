# Guide for AI coding agents

This file is for AI agents (Claude Code, Codex, Copilot, Cursor, …) and for humans who want the
short version. Read it fully before changing anything. `CLAUDE.md` just imports this file.

## What this is

depviewer shows the dependencies of a Java code base as arcs next to a collapsible
module › package › file › type › member tree, levelizes siblings, highlights cycles and lets users
define their own groupings (views). It is deliberately small: **no build tool, no dependencies,
no frameworks** — the depviewer binary, the toolchain of the scanned language and a browser are
all a user needs. A clone needs Go and a JDK 17+.

| File | Role |
|---|---|
| `src/depviewer/` | The jvm extractor ([BB-011](spec/wiki/building-blocks/BB-011-jvm-extractor.md)), Java 17, JDK only, package `depviewer`: a separate process the core starts like the other extractors. `JvmExtractor` speaks the extractor contract (`--describe`, the request, the fragment), runs `JavaScanner` = javac Trees API (parses *and attributes*, exact; `JavaGroups` compiles one javac run per module when two modules declare a class with the same name, [FR-099](spec/wiki/functional-requirements/FR-099-keep-classes-with-the-same-name-in-different-modules.md)) and `KotlinScanner` (on `KotlinDeclarations` and `KotlinTokens`) = built-in lexer/parser, name-based resolution ([FR-004](spec/wiki/functional-requirements/FR-004-analyse-kotlin-by-name.md)), and prints its model as a fragment in the model's own order; `ClassFiles` reads class files and `ClassMode` links what they use to the model with `--classes` ([FR-070](spec/wiki/functional-requirements/FR-070-read-dependencies-from-compiled-classes.md)); `Classpath` builds the classpath from the request, `target/classpath.txt` and the jars in `target/dependency`, `lib` and `libs` ([FR-106](spec/wiki/functional-requirements/FR-106-read-what-an-existing-build-wrote.md)); `Root` is a source root of the request and `Failed` a run that cannot go on; `src/architecture.json` holds its layers (entry point, scanners, scanner support, model) and forbids cycles, and `./depviewer check src` checks them; `Model` = the nodes, edges, packages and externals the two scanners build; `Json` = minimal JSON reader and writer. The `depviewer` wrapper compiles it into `build/depviewer-classes`; a release build embeds it as `build/depviewer.jar`. |
| `spec/` | **The spec and the backlog.** Requirements and architecture as a [systems42](https://systems42.org) wiki (req42 + arc42): goals, functional and quality requirements, constraints, building blocks, decisions (ADR 0001 is [DR-001](spec/wiki/decisions/DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract.md)) and open issues. Start here for any change. Read `spec/AGENTS.md` before you work there. Its content and commit rules apply inside `spec/`, its `capture` and `implement` workflows govern every change (see Workflow), and its [writing style](spec/_system/writing-style.md) binds all text in the repository, including code comments, UI text and PR descriptions. Its source and Issue rules apply to the wiki only. Skills live in [`.claude/skills/`](.claude/skills/). The old `docs/specs/`, `docs/adr/` and GitHub issues are archived in `spec/raw/ingested/` ([ISS-014](spec/wiki/issues/ISS-014-does-this-wiki-replace-docs-specs-and-docs-adr.md)). |
| `go.mod`, `cmd/depviewer/`, `internal/` | **The scanner core** ([BB-016](spec/wiki/building-blocks/BB-016-go-scanner-core.md)), in Go, which replaced the Java core ([FR-071](spec/wiki/functional-requirements/FR-071-ship-the-scanner-core-as-one-go-binary.md)). Standard library only ([CON-013](spec/wiki/constraints/CON-013-the-scanner-core-is-go-with-the-standard-library-only.md)). It finds sources and chooses toolchains ([FR-010](spec/wiki/functional-requirements/FR-010-choose-the-toolchain-in-a-fixed-order.md)), runs the extractors and merges their fragments ([FR-072](spec/wiki/functional-requirements/FR-072-scan-with-the-go-core.md)), resolves views and the architecture file for `--views` ([FR-073](spec/wiki/functional-requirements/FR-073-resolve-views-and-the-architecture-file-in-the-go-core.md)), runs `check` ([FR-074](spec/wiki/functional-requirements/FR-074-run-check-in-the-go-core.md)) and answers `query` ([FR-045](spec/wiki/functional-requirements/FR-045-query-dependents-dependencies-paths-and-cycles.md)). `internal/jsonv` = JSON on `encoding/json`, with ordered keys and strings escaped for the viewer's `<script>`; `model` = nodes, edges, provenance and the JSON writer; `discover` = modules and files, walked in the file system's order; `toolchain` = candidates, `--describe`, the extractor run and the merge; `arch` = the architecture file, selectors, group precedence, rules, the reports of `check`, the model check of `check --model`, the views embedded in the viewer, the text of `describe`, `Planned`, the rules applied to a dependency `query allowed` asks about, `MarkNew`, the new dependencies of a cycle for `check --before`, the SARIF report and `Touches`, whether a violation's source is in a file `check --changed` lists; `query` = the answers of `query`: selections, elements by level, the shortest path, the cycles and whether a dependency is allowed ([FR-081](spec/wiki/functional-requirements/FR-081-ask-whether-a-dependency-is-allowed.md)), as text or JSON; `cli` = options, messages and output (invalid arguments exit 2, [FR-078](spec/wiki/functional-requirements/FR-078-reject-misuse-of-the-command-line-with-exit-code-2.md)), `help.go` the help of each command ([FR-077](spec/wiki/functional-requirements/FR-077-explain-each-command-in-its-help.md)), `check.go` the `check` command, `review.go` its SARIF report ([FR-049](spec/wiki/functional-requirements/FR-049-report-violations-as-sarif.md)), the paths it names and `--changed` ([FR-050](spec/wiki/functional-requirements/FR-050-check-only-the-files-a-change-touches.md)), `query.go` the `query` command, `describe.go` the `describe` command ([FR-082](spec/wiki/functional-requirements/FR-082-describe-the-architecture-in-a-few-lines.md)), `mcp.go` and `mcptools.go` the MCP server `depviewer mcp` ([FR-047](spec/wiki/functional-requirements/FR-047-serve-scan-query-and-check-over-mcp.md), [BB-015](spec/wiki/building-blocks/BB-015-mcp-server.md)), whose tools run the binary's own command line in a child process; `bundle` = unpacks the embedded files into `<user cache>/depviewer/<hash>/` and runs the one-time `npm ci` and `dart pub get` there behind done markers. It finds the viewer through `--template` (one file) or the parts in `DEPVIEWER_HOME/viewer/`, the extractors through `DEPVIEWER_HOME` and the jvm extractor through `DEPVIEWER_JVM_EXTRACTOR` (a jar or a classes folder), else `DEPVIEWER_HOME/build/depviewer-classes`, and a release build falls back to its embedded files; it never looks in the current folder. Build: `go build -o build/depviewer-go ./cmd/depviewer`. A release build ([FR-076](spec/wiki/functional-requirements/FR-076-build-release-binaries-for-six-platforms.md)) has the tag `release`: `embed.go` at the root then fills the `fs.FS` that `files.go` declares with `viewer/`, `build/depviewer.jar` and the extractors. `scripts/build-binaries.sh` builds the jar and the six binaries; `.github/workflows/release.yml` publishes them for a tag `vX.Y.Z`, with `SHA256SUMS` and the Homebrew formula `scripts/formula.sh` writes into the tap `flbaue/homebrew-depviewer` (secret `HOMEBREW_TAP_TOKEN`). |
| `viewer/` | Viewer template in parts ([QR-013](spec/wiki/quality-requirements/QR-013-hand-written-files-have-at-most-500-lines.md)): `10-page.html` (license notice, CSS, HTML, `<script>`), `20-data.js`, `30-analysis.js` and `40-panel.js` (one IIFE across the three) and `50-end.html`. The core joins the parts (`NN-name.html` and `NN-name.js`; other files such as `.DS_Store` are skipped) in name order into one self-contained HTML file with inline CSS and vanilla JS and replaces `/*DEPS_DATA*/null` with the model and `/*DEPS_VIEWS*/null` with exported views. `check.sh` joins them the same way into `build/viewer.html` for the checks that read the viewer's source. |
| `depviewer` | POSIX shell wrapper for a clone ([BB-001](spec/wiki/building-blocks/BB-001-depviewer-wrapper-script.md), [FR-075](spec/wiki/functional-requirements/FR-075-replace-the-java-core-with-the-binary.md)): compiles `src/depviewer/` into `build/depviewer-classes` and builds the core into `build/depviewer-go`, each when a source or folder changed, then runs the core with `DEPVIEWER_HOME` set to the clone and without `DEPVIEWER_JVM_EXTRACTOR`. Users download the binary instead. |
| `extractors/typescript/` | TypeScript/JavaScript extractor: `extract.mjs` on the TypeScript compiler API (Node). Pinned in `package-lock.json`. |
| `extractors/dart/` | Dart extractor: `bin/extract.dart` on `package:analyzer`. Pinned in `pubspec.yaml`/`pubspec.lock`. |
| `extractors/go/` | Go extractor ([BB-017](spec/wiki/building-blocks/BB-017-go-extractor.md)): `extract.go` on `golang.org/x/tools/go/packages` and `go/types`, `x/tools` vendored; `load.go` loads the modules a `go.work` lists in one `go/packages` load and every other module alone; objects are keyed by the place they are declared, so fields of the same name in two structs stay apart. `describe.go` (standard library only, `//go:build ignore`) is the `--describe`, run with `go run` in an empty folder, so an older go can say which version it is. The core compiles the extractor with the chosen `go` once per extractor version, source hash and Go version into `<user cache>/depviewer/go/<extractor>-<go>-<hash>/`, behind a done marker, with `GOTOOLCHAIN=local GOWORK=off GOFLAGS=-mod=vendor GOPROXY=off`, and starts it with the `bin` folder of that go's `GOROOT` first on the `PATH`. Pinned in `go.mod`/`go.sum` + `vendor/`. `go:embed` takes no other module, so `scripts/build-binaries.sh` copies it to `build/_go-extractor/` with `go.mod` as `go.mod.embed`, the release build embeds that copy, and the bundle writes `go.mod.embed` back as `go.mod`. |
| `action.yml`, `scripts/action.sh` | The GitHub Action ([FR-079](spec/wiki/functional-requirements/FR-079-run-the-check-in-a-github-action.md)), a composite action at the repository root: `action.sh install` downloads the release binary for the runner and checks it against `SHA256SUMS`, `check` runs `check --format sarif` with the inputs, the upload uses `github/codeql-action/upload-sarif`, and `result` lists the violations (as workflow-command annotations without the upload) and fails like `check`. The scan's messages and the list of violations are printed between `::stop-commands::` and a random token, and the annotations escape their values, so a name from the scanned code cannot start a workflow command (problem matchers of other steps still read the log, see `docs/code-review.md`). The `action` step of `check.sh` runs the script on a Git copy of the fixture; the CI job `action` runs `uses: ./` on Linux, macOS and Windows runners. |
| `scripts/check.sh` | **The** check. Run it before you say you are done. `scripts/check.sh <step>...` runs only the named steps, `--list` shows them. Each step is a function `step_<name>` in `scripts/check/*.sh`; `precision.sh` pins the Kotlin compiler and Lombok, which only the tests use, with their SHA-256 and downloads them into `build/tools`; `needs.sh` builds what several steps need (the fixture models, the views of the UI scenarios) once per run, so that every step also runs alone. |
| `.agents/skills/` | Spec-wiki skills, symlinked from `spec/.agents/skills/` so Vibe finds them by default: [capture](.agents/skills/capture/SKILL.md), [grill-requirements](.agents/skills/grill-requirements/SKILL.md), [implement](.agents/skills/implement/SKILL.md), [recover](.agents/skills/recover/SKILL.md), [requirements-wiki](.agents/skills/requirements-wiki/SKILL.md). Also linked for Claude Code in [`.claude/skills/`](.claude/skills/). |
| `.claude/agents/` | Claude Code subagents, each on the model its task needs: [reviewer](.claude/agents/reviewer.md) (Opus, high effort) for the fresh-session review of rule 5, [check-runner](.claude/agents/check-runner.md) (Sonnet) runs `check.sh` and reports failures, [code-search](.claude/agents/code-search.md) (Haiku) answers read-only lookups. The main session keeps the model it was started with. |
| `scripts/mutation.sh`, `.golangci.yml` | Mutation testing of the Go core with gremlins, pinned in the script and CI, at least 80 % efficacy and mutant coverage ([QR-012](spec/wiki/quality-requirements/QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants.md)); slow, so CI runs it in a job of its own. The golangci-lint configuration: default linters and `gocyclo` at most 10 ([QR-011](spec/wiki/quality-requirements/QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10.md)), for tests too. |
| `test/fixture/`, `test/fixture-ts/`, `test/fixture-dart/` | Small projects with known dependencies per language (Java + Kotlin, TypeScript/JavaScript, Dart), each with a deliberate cycle and some unresolvable or external references. `test/fixture-ts-mono/` is a TypeScript monorepo with two workspace packages; `check.sh` links them into `node_modules` in a copy. `test/fixture-go/` is a Go workspace (`go.work`) with a vendored, a missing and a too-new module ([FR-053](spec/wiki/functional-requirements/FR-053-analyse-go.md)). `test/fixture-flutter/` is a Flutter app with an `android/` folder ([FR-069](spec/wiki/functional-requirements/FR-069-give-native-platform-modules-of-flutter-apps-useful-names.md)). `test/fixture-maven/` is a Maven project with three modules, two of which declare `ex.util.Helper` ([FR-099](spec/wiki/functional-requirements/FR-099-keep-classes-with-the-same-name-in-different-modules.md)). |
| `test/checks/` | Model assertions: `jvm.py`, `maven.py`, `flutter.py`, `classes.py` (the fixture built and scanned with `--classes`), `typescript.py`, `typescript_mono.py`, `dart.py`, `go.py` (one per fixture) on top of `common.py`. Viewer assertions on DOMs dumped by headless Chrome: `viewer_arcs.py` (arc geometry), `viewer_perf.py` (timings on the large model). The Go tests `TestSelectorCheckFixture` and `TestAssignCheckFixture` in `internal/arch` check selectors on the scanned fixture models ([FR-027](spec/wiki/functional-requirements/FR-027-select-code-by-patterns.md)) and assignment precedence and overlaps on the fixture with `test/fixture-architecture.json` ([FR-028](spec/wiki/functional-requirements/FR-028-decide-each-elements-group-by-precedence.md)); they skip without the models `check.sh` passes them. `TestDecideCases` writes 300 random views over the fixture model with the group the core gives each element, and `viewer_decide.mjs` checks that the viewer's `decide()`, taken from the viewer, puts every module, package, file and external in that group ([FR-041](spec/wiki/functional-requirements/FR-041-show-pattern-assignments-as-by-pattern.md)). `contract.py` checks one extractor run (request and raw fragment, kept with `DEPVIEWER_FRAGMENTS`) against the extractor contract ([CC-002](spec/wiki/crosscutting-concepts/CC-002-extractor-contract.md)), whatever its language. `same_data.py` compares two models or JSON reports as parsed data, apart from `generated`, and shows the first place where they differ (rule 3 below); its `json-unordered` mode also ignores the order of nodes and edges, for the CI job that compares a Windows scan with a Linux one, and fails on two nodes with the same key (`check.sh` tests it first). `internal/cli/testdata/check/` holds the reports the former Java core wrote on two small models (one without file paths), which the Go unit tests compare byte for byte. `rules.py` checks the JSON report of `check` on the fixture ([FR-038](spec/wiki/functional-requirements/FR-038-report-violations-as-versioned-json.md)); the rule cases themselves run in `check.sh` on copies of the fixture in `build/rules/`. `query.py` checks the JSON answers of `query` on the fixture ([FR-045](spec/wiki/functional-requirements/FR-045-query-dependents-dependencies-paths-and-cycles.md)); `check.sh` checks the text and the exit codes. `allowed.py` checks the JSON answers of `query allowed` on the fixture ([FR-081](spec/wiki/functional-requirements/FR-081-ask-whether-a-dependency-is-allowed.md)). `sarif.py` checks a SARIF report: the fields GitHub code scanning requires, and one result per violation of the JSON report, a violation between two elements at its file and line ([FR-049](spec/wiki/functional-requirements/FR-049-report-violations-as-sarif.md)). `workflow_commands.py` reads a log of the action as the runner does and fails on a workflow command the action did not mean, such as one in a name from the scanned code. `mcp.py` speaks MCP to `depviewer mcp` over stdio and compares its tools' answers with the CLI's ([FR-047](spec/wiki/functional-requirements/FR-047-serve-scan-query-and-check-over-mcp.md)). `describe.py` checks that the text of `describe` names every group, each layer order and every rule of an architecture file in at most 30 lines ([FR-082](spec/wiki/functional-requirements/FR-082-describe-the-architecture-in-a-few-lines.md)). `embedded_violations.py` checks that a viewer built with `--views` embeds the violations `check` reports ([FR-073](spec/wiki/functional-requirements/FR-073-resolve-views-and-the-architecture-file-in-the-go-core.md)). `viewer_contrast.py` checks the text contrast of the viewer in light and dark ([QR-008](spec/wiki/quality-requirements/QR-008-the-viewer-reads-well-in-light-dark-and-on-a-narrow-screen.md)). `agent_doc.py` checks that the output samples of `docs/agents.md` match what its commands print, in the `check.sh` step that runs the page on a copy of the fixture ([FR-046](spec/wiki/functional-requirements/FR-046-document-depviewer-for-ai-agents.md)), and writes the files the page shows in blocks marked `file=<path>`: the step runs the two hooks and reads the skill ([FR-083](spec/wiki/functional-requirements/FR-083-document-agent-hooks-and-a-skill.md)). `wiki_ids.py` checks that every wiki page and source record has a unique ID that matches its filename. `wiki_links.py` checks the wiki for broken links, one-sided `related:` links and sources whose archived original in `spec/raw/` changed (drift of a living doc such as `AGENTS.md` stays an inspect finding). `file_sizes.py` checks that hand-written files have at most 500 lines ([QR-013](spec/wiki/quality-requirements/QR-013-hand-written-files-have-at-most-500-lines.md)), apart from the files in `oversized.txt`, which may not grow. It counts tracked and staged files, so `git add` a new file before you run it. |
| `test/ui/` | UI scenarios that click through the generated viewer, on Playwright Test pinned in `package.json`/`package-lock.json` ([QR-010](spec/wiki/quality-requirements/QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario.md)). Run `npm ci` there once; `check.sh` runs them on the pages it builds and skips them with a note when Playwright Test is not installed. |
| `test/gen_large.py` | Generates a large synthetic model (~10,000 rows, ~38,000 arcs at member level) embedded in the viewer, for the performance check ([QR-001](spec/wiki/quality-requirements/QR-001-the-viewer-stays-responsive-on-large-projects.md)). |
| `test/fixture-views.json` | A "Layers" view used by the headless browser smoke test and the screenshots. |
| `test/fixture-architecture.json` | The same view as an architecture file, with `match` patterns and the rules `layering`, `domain-pure` and `no-pkg-cycles`. `check` on the fixture with it exits 1. |
| `scripts/screenshots.sh` | Regenerates `docs/screenshot-{light,dark}.png` for the README. Run it after visible UI changes and look at the result. |

## Workflow: spec first, then test-driven

The spec in `spec/` drives every change, and its workflows are the process. Do not restate them
here or work around them. Paths in `spec/AGENTS.md`, its workflows and its skills are relative to
`spec/`, so run their scripts from there.

Every change goes on a feature branch and into a PR that the maintainer merges, wiki changes
included ([commit policy](spec/AGENTS.md#commit-policy)). A branch name your harness requires
replaces `implement/<id>-<slug>`. For a feature or behaviour change, outside contributors open a
GitHub issue first (see [CONTRIBUTING.md](CONTRIBUTING.md)). The maintainer approves their plan
there, and that comment, linked in the PR, is the approval `implement.md` asks for.

- **A new idea or changed behaviour** becomes requirements with the [capture](.claude/skills/capture/SKILL.md) skill
  ([capture.md](spec/_system/workflows/capture.md), grill-gated, see
  [spec/AGENTS.md](spec/AGENTS.md)). Its source goes into `spec/raw/`, which the human owns. Write
  no code for it until the maintainer selects the requirement.
- **Building a requirement** runs the [implement](.claude/skills/implement/SKILL.md) skill
  ([implement.md](spec/_system/workflows/implement.md)): readiness, a plan the maintainer approves,
  the `Implements:` trailer, a criterion-by-criterion evidence table, the `delivery` fields, the
  log entry and one PR the maintainer merges. Implement only requirements merged to `main`. If
  the maintainer names one whose capture PR is still open, say so and wait for the merge. If an
  open PR changes the selected page, ask the maintainer which version to build.
- **A small bug fix** that changes no specified behaviour skips both, but not the rules below.
- **A change with no user-visible behaviour** (refactor, docs, CI, tooling, this file) skips both
  as well. Rule 1 does not apply: the existing checks must stay green instead.
- **A wiki-only PR** (capture, inspect) needs none of rules 1 to 4, but rule 5 applies.

Inside that loop, depviewer adds these rules:

1. **Tests first, and watch them fail.** Turn each criterion (for a bug fix: the bug) into a
   check: fixture code plus assertions in `test/checks/<fixture>.py` for the scanner,
   `scripts/check.sh` (headless smoke test) for the viewer. Run them and confirm they fail for the
   right reason. If a test fails because the test itself was wrong, fix the test and say so in the
   commit. Do not weaken a test to make an implementation pass.
2. **Implement until green**, then run the whole `scripts/check.sh`.
3. **Check for regressions on real code**: rescan a larger project with the previous scanner
   version (`git archive HEAD | tar -x -C <tmp>`, build the core and compile `src/` there) and the
   new one and compare the two JSON files without `generated` byte for byte
   ([QR-006](spec/wiki/quality-requirements/QR-006-internal-refactors-do-not-change-the-output.md)).
   Differences must be intended. `test/checks/same_data.py json` shows the first place where the
   data differs.
4. **Update the docs and the wiki**: `docs/usage.md`, `languages.md`, `viewer.md`, `agents.md`,
   `quick-start.md` (the README only for the overview), this file if behaviour or invariants
   changed, and on the requirement pages `release` (e.g. `delivered`) and affected child
   requirements, which `implement.md` does not cover.
5. **Review in a fresh agent session** (for AI-assisted changes) after rules 1 to 4 (in an
   `implement` run, after its criterion check in step 5) and before the PR. Commit everything
   first, so the diff below holds the whole change. Start a new session, or a subagent that does
   not inherit your conversation (not a fork; in Claude Code, the `reviewer` subagent). Point it at the repository, the diff against the
   freshly fetched base (`git fetch origin main && git diff origin/main...HEAD`, because a local
   `main` may be stale), the requirement pages if any, and this file. Do not hand it your reasoning
   or your evidence table. Ask it for correctness bugs, broken invariants (below), criteria the
   change does not meet, missing or weakened tests, and stale docs, not style. Fix every finding
   (with a test where it is a bug) or note why not, run `scripts/check.sh` again, and review again
   in a new fresh session if the fixes changed behaviour. In an `implement` run, if a fix changes
   the approved outcome, ask for renewed approval and update the criterion table first
   (`implement.md` step 4). Without a way to start a fresh session, say so in the PR instead of
   calling your own review independent.

## How to verify your change

```sh
scripts/check.sh
```

While you work, run only the steps your change touches, e.g. `scripts/check.sh rules ui`
(`scripts/check.sh --list` shows the steps). A step builds what it needs, but runs no other step's
checks, so finish with the whole run.

It fails without Go, or outside a Git clone. On macOS, when the `java` on the `PATH` is the stub
`/usr/bin/java`, with which the scans hang, it puts the JDK `/usr/libexec/java_home` names first on the
`PATH`, and stops when that is older than 17. A check whose toolchain is
missing is skipped, not failed, and so is the one that downloads (set `DEPVIEWER_CHECK_NETWORK=1` to run it), and the run ends with the list of what did not run: read it before
you call a change verified. Toolchains from a version manager (fnm, nvm, sdkman, asdf) are often
not on the `PATH` of a non-interactive agent shell; activate them first, e.g. `eval "$(fnm env)"`.
Only one run per clone: the steps share `build/`, so a second run stops at once. Agents that work in
parallel each use a `git worktree` of their own (`git worktree add ../depviewer-<slug> -b <branch>
origin/main`), which also keeps them from switching the branch under one another. The whole run takes
several minutes; a harness that kills long commands can run it step by step. It compiles the jvm extractor with `-Xlint:all -Werror`, vets, builds, tests
and lints the Go core (golangci-lint only at the pinned version), checks that the wrapper rebuilds
and uses what changed in a clone, builds the release binary for this machine and scans the fixtures
with it outside the clone, scans the fixture, checks the model, checks the
generated HTML, syntax-checks the viewer script (if `node` exists) and loads the generated viewer in
headless Chrome to confirm it renders rows, arcs and the embedded view (if Chrome exists). CI
(`.github/workflows/check.yml`) runs everything on every push to `main`, with nothing skipped, and
in more jobs builds the six release binaries, compares a Windows scan with a Linux one and runs the
GitHub Action of `action.yml` on a copy of the fixture. On a
pull request, `scripts/ci-changes.sh` picks the jobs from the changed files: a change only to `spec/`
runs just the steps `wiki` and `sizes`, the mutation tests run only for a change to the Go module or
its lint and mutation settings, and the binaries and the action only for a change outside `spec/`, `docs/`,
`test/ui/` and the top-level Markdown files. A change to the workflows or to that script runs every
job. The step `wiki` also runs `test/checks/wiki_links.py`, the tests of `spec/_system/scripts/`,
`metamodel-lint.py` (these two need PyYAML), and the classifier's self-test. Delivery drift
(`delivery.py`) stays with the manual inspect run.

The UI scenarios in `test/ui/` click through the viewer, but they cannot judge how it looks. **For any change to the viewer's behaviour or looks,
also open `build/fixture.html` in a browser and try the feature yourself** — if you can drive a
browser, do it; otherwise say plainly in your summary that the UI was not tried. Check both light
and dark mode and a narrow (phone) width if you touched layout or CSS.

When you change what the scanner emits on purpose, update `test/checks/` in the same commit.
When you fix a scanner bug, add the case to the fixture and a check that fails without your fix
(`check.sh` must have failed before the fix; confirm it).

## Data model (scanner → viewer contract)

```jsonc
{
  "title": "…", "generated": "yyyy-MM-dd HH:mm", "errors": 0,
  "analysis": [ { "language": "java|kotlin|typescript|dart|go", "modules": ["name"], "tool": "javac", "version": "21.0.5",
                  "source": "override|project|path|pinned", "exact": true, "extractor": { "name": "…", "version": "…" },
                  "trusted": true /* only with --trust-project */ } ],
  "edgeKinds": ["uses", "extends", "implements", "call", "new", "access"],
  "nodes": [ { "n": "name", "k": "kind", "p": parentIndex, "l": line, "loc": lines,
               "t": 1 /*test*/, "s": 1 /*static*/, "v": "+|#|-|~", "q": "qualified.name", "path": "src/…/X.java" } ],
  "edges": [ [fromIndex, toIndex, kindIndex, count, [line, …]] ]
}
```

- Node kinds: `module`, `package` (one node per name segment; the viewer merges chains),
  `file`, `class|interface|enum|record|annotation|object|typealias|namespace|mixin|extension`,
  `ctor|method|field|enumconst` (top-level functions/variables of Kotlin, TypeScript, Dart and Go are
  direct children of their `file`); folder-based packages (TypeScript, Dart, Go) carry `"sep": "/"`,
  `ext-root`, `ext-package`, `ext-type`. Optional fields are omitted when empty/default.
- **Parents always come before children** in `nodes`; the viewer relies on it.
- Edges go from the innermost declaring element (member, or type for `extends`/annotations) to the
  most specific target that exists in the model (member → type → external top-level type).
  Imports, `this`/`super`, local variables and compiler-generated code produce no edges.
- `analysis` (provenance, [FR-011](spec/wiki/functional-requirements/FR-011-record-the-provenance-of-every-language-and-module.md)) has one entry per language and set of
  modules, in scan order. Rule violations take `exact` from it. It holds no local paths: models
  are shared. Without `--trust-project` a scan runs no code of the project
  ([CON-014](spec/wiki/constraints/CON-014-a-scan-runs-no-code-of-the-scanned-project.md)): no
  toolchain from the project folder, javac with `-proc:none`.
- Keep the JSON compact; real projects have hundreds of thousands of edges.

## Adding a language

Read the accepted decision [DR-001](spec/wiki/decisions/DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract.md),
[CC-009](spec/wiki/crosscutting-concepts/CC-009-fragment-format.md) (fragment format) and
[CC-002](spec/wiki/crosscutting-concepts/CC-002-extractor-contract.md) (contract) first (every language is an extractor, run once per scan and chosen
toolchain, using the user's toolchain first; Java and Kotlin, TypeScript, Dart and Go already are), then follow the workflow above:

1. Requirements in `spec/` (from a source in `spec/raw/`, with `capture`, then `implement` once
   the maintainer selects a child): refine the language's FR (e.g. [FR-053](spec/wiki/functional-requirements/FR-053-analyse-go.md))
   into child requirements for toolchain, sources, model mapping, dependency rules and fixture
   expectations, as [FR-006](spec/wiki/functional-requirements/FR-006-analyse-dart-with-the-dart-analyzer.md) does for Dart.
2. Fixture `test/fixture-<language>/` and `test/checks/<language>.py`; add both to
   `scripts/check.sh` as a step: an entry in its `STEPS`, a function `step_<language>` in
   `scripts/check/` (skip with a note when the toolchain is missing) and a `need_<language>` in
   `needs.sh` for the scan that other steps (`contract`, `release`, `browser`) use. Add the
   toolchain to the CI workflow. Watch the checks fail.
3. Extractor in `extractors/<language>/`, written against the language's official tooling, with
   pinned dependencies, speaking the contract: `--describe`, the request file, the fragment with
   `contract: 1`. Discovery, toolchain candidates and the extractor command go into the core
   (`internal/discover`, `internal/toolchain`). File lists and test flags are computed in the core
   and passed to the extractor.
   `check.sh` runs `test/checks/contract.py` on every run; add the language's fixture to that step.
4. Read the extractor's full output on the fixture for wrong dependencies the checks do not
   cover, and compare a Java-only project against the previous version (must be identical).

When the API of a toolchain library is new to you, read its installed sources (e.g. in the pub
cache or `node_modules`) instead of writing from memory - the Dart analyzer API in particular
changes between major versions.

## Invariants that are easy to break

- **Persisted view keys.** User views (localStorage, exported JSON, `--views`) assign elements by
  key: `R:<module>`, `P:<module>:<package>`, `F:<module>:<path>`, `X`, `XP:<package>`,
  `XT:<qualified type>`. Changing how these are built silently breaks everyone's saved views. If
  you must, add a migration in `loadViews()`.
- Exported view format: `{ "version"?: 1, "current"?: id, "views": [ { id, name, groups: [{id, name, color, parent?: groupId, match?: [selector]}], assign: { key: groupId | "" }, rules?: [rule] } ] }`;
  `""` means "explicitly ungrouped" (overrides an assigned ancestor), so a group id must not be `""`
  (the core rejects it in an architecture file and in `--views`). `parent` nests a group; a
  missing parent or a parent loop (hand-edited files) must degrade to a top-level group, never hang
  or crash — `inGroup()` guards the walks.
- Embedded views may also carry what the scanner resolved: `matched` (`{ key: groupId }`, the first
  group whose pattern selects the element itself), `excluded` (`{ key: [groupId] }`, groups a `!` selector keeps the element out
  of, which it then never inherits) and `violations` (`[{ rule, severity, exact, kind, edges: [[from, to]] }]`,
  node indices of this model; `no-ungrouped` has `keys` instead of `edges`). They never go into localStorage or an export, and a manual `assign`
  entry wins over a `matched` entry on the same element (`decide()`, which mirrors
  `arch.Resolve` in `internal/arch`).
- The two template markers must stay in `viewer/` exactly once each (`check.sh` enforces it).
- The license notice at the top of `viewer/10-page.html` must stay in the first lines: the license, the
  copyright holder, the repository and that the license does not cover the embedded data
  ([CON-008](spec/wiki/constraints/CON-008-depviewer-is-open-source-under-the-agpl.md); `check.sh` enforces it).
- Everything inserted with `innerHTML` goes through `esc()`. Names come from scanned code and
  user input — never interpolate them raw. The core's JSON writer (`internal/jsonv`) escapes `<`,
  `>` and `&` so the data cannot close the `<script>` element. A `json.RawMessage` it writes as it is,
  unescaped: keep that for the MCP server's request ids and never put one in the viewer.
- `document.body.dataset.rows/arcs/view/labels` (and `bench` with `?bench`) are read by the smoke
  test; keep them. `rows`/`arcs` count the whole tree, not what is in the DOM.
- Rows and arcs are virtualised ([CC-007](spec/wiki/crosscutting-concepts/CC-007-virtualised-rendering-of-rows-and-arcs.md)): only rows `win.lo..win.hi`
  are in `#rows`. Never map DOM children to `rows` by index; use `data-r` / `rowEl(r)`, and expect
  `rowEl` to return `null` for rows outside the window.

## Conventions

- jvm extractor: Java 17 language level, standard library only (`src/depviewer/`). Keep
  `javac -Xlint:all` warning-free.
- Go core: the latest Go release, named in `go.mod` (now 1.27.4), standard library only, unit tests with `testing` only.
  `gofmt`, `go vet` and golangci-lint clean, no function above complexity 10 and no `//nolint` for
  `gocyclo`. For odd input the core does what Go does. It does not copy JDK behaviour (Java's
  number format, error texts, regex or string quirks) of the former Java core
  ([FR-071](spec/wiki/functional-requirements/FR-071-ship-the-scanner-core-as-one-go-binary.md)).
- Viewer: vanilla JS in one IIFE, no external scripts, fonts or CDNs (it must work offline from
  `file://`). Colours are CSS variables on `:root` with light and dark variants — add new colours
  to all three blocks. Browser storage access stays wrapped in `try/catch` (it throws in some
  contexts, e.g. sandboxed previews).
- Prefer small, focused changes; match the surrounding style; no new tooling or dependencies
  without asking the maintainer first.
- A file you write by hand has at most 500 lines ([QR-013](spec/wiki/quality-requirements/QR-013-hand-written-files-have-at-most-500-lines.md)).
  Split a file before it grows past that. A file in `test/checks/oversized.txt` may not grow: when
  you change it, move code out, and take it off the list once it has at most 500 lines.
- Do not commit generated output (`build/`, `deps.html`, `*.json` from scans) or data scanned from
  projects you do not own — the model contains their class and method names.

## Commits and pull requests

- One logical change per commit, imperative subject line, body explains *why*.
- Disclose AI assistance with a trailer, e.g. `Co-Authored-By: <Model name> <noreply@…>` or
  `Assisted-by: <tool>` — see CONTRIBUTING.md.
- PR description: what changed, why, how it was verified (paste the `check.sh` result; say what you
  tried by hand in the browser and what you did not), and the fresh-session review: each finding
  and whether it was fixed or why not. For a requirement, it also holds what `implement.md`
  asks for (the approved plan and the criterion table).
