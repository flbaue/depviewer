# Guide for AI coding agents

This file is for AI agents (Claude Code, Codex, Copilot, Cursor, …) and for humans who want the
short version. Read it fully before changing anything. `CLAUDE.md` just imports this file. Each
area below has an `AGENTS.md` of its own: read it before you change something in that area, also
a file at the root that the map below assigns to it.

## What this is

depviewer shows the dependencies of a Java code base as arcs next to a collapsible
module › package › file › type › member tree, levelizes siblings, highlights cycles and lets users
define their own groupings (views). It is deliberately small: **no build tool, no dependencies,
no frameworks** — the depviewer binary, the toolchain of the scanned language and a browser are
all a user needs. Building it yourself needs Go, and a JDK 17+ for Java and Kotlin.

| Area | Role | Guide |
|---|---|---|
| `spec/` | **The spec and the backlog**: requirements and architecture as a [systems42](https://systems42.org) wiki (req42 + arc42). Start here for any change. Its `sys42-capture` and `sys42-implement` skills govern every change, its own rules are in [`spec/custom/conventions.md`](spec/custom/conventions.md), and its [writing style](spec/_system/writing-style.md) binds all text in the repository, including code comments, UI text and PR descriptions. Its content and commit rules apply inside `spec/`, its source and Issue rules to the wiki only. ADR 0001 is [DR-001](spec/wiki/decisions/DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract.md). Skills live in [`.claude/skills/`](.claude/skills/); the method comes from [systems42 meta](https://github.com/systems42-org/meta) and is refreshed with its `new-project.sh sync`, after which the local fixes that [`spec/custom/conventions.md`](spec/custom/conventions.md) lists are applied again. The old `docs/specs/`, `docs/adr/` and GitHub issues are archived in `spec/raw/ingested/` ([ISS-014](spec/wiki/issues/ISS-014-does-this-wiki-replace-docs-specs-and-docs-adr.md)). | [spec/AGENTS.md](spec/AGENTS.md) |
| `go.mod`, `cmd/depviewer/`, `internal/`, `embed.go`, `embed_nojvm.go`, `files.go` | **The scanner core** in Go, standard library only ([BB-016](spec/wiki/building-blocks/BB-016-go-scanner-core.md)): discovery, toolchains, extractor runs and merge, views, `check`, `query`, `describe`, the MCP server, the release build. | [internal/AGENTS.md](internal/AGENTS.md) |
| `extractors/jvm/` | The jvm extractor for Java and Kotlin ([BB-011](spec/wiki/building-blocks/BB-011-jvm-extractor.md)), Java 17, JDK only. | [extractors/jvm/AGENTS.md](extractors/jvm/AGENTS.md) |
| `extractors/` | The TypeScript/JavaScript extractor on the TypeScript compiler API (Node), the Dart extractor on `package:analyzer` and the Go extractor on `go/packages` and `go/types` ([BB-017](spec/wiki/building-blocks/BB-017-go-extractor.md)), each with pinned dependencies. | [extractors/AGENTS.md](extractors/AGENTS.md) |
| `viewer/` | The viewer template in parts, joined into one self-contained HTML file. | [viewer/AGENTS.md](viewer/AGENTS.md) |
| `scripts/`, `action.yml`, `.github/`, `.golangci.yml` | `scripts/build.sh` builds `build/depviewer` like a release ([FR-108](spec/wiki/functional-requirements/FR-108-build-depviewer-from-a-clone-like-a-release.md)); **the** check `scripts/check.sh`, CI, mutation tests and the lint settings, the GitHub Action, release and screenshots. | [scripts/AGENTS.md](scripts/AGENTS.md) |
| `test/` | Fixtures per language, the model and viewer assertions in `test/checks/`, the UI scenarios in `test/ui/`. | [test/AGENTS.md](test/AGENTS.md) |
| `.claude/agents/`, `.claude/skills/`, `.agents/skills/` | Claude Code subagents, each on the model its task needs: [reviewer](.claude/agents/reviewer.md) (Opus, high effort) for the fresh-session review of rule 5, [check-runner](.claude/agents/check-runner.md) (Sonnet) runs `check.sh` and reports failures, [code-search](.claude/agents/code-search.md) (Haiku) answers read-only lookups; the main session keeps the model it was started with. The spec-wiki skills (`sys42-capture`, `-implement`, `-inspect`, `-recover`, `-report`, `-resolve`) are symlinked from `spec/.agents/skills/` into `.agents/skills/`, so Vibe finds them by default, and into `.claude/skills/`. | |

## Workflow: spec first, then test-driven

The spec in `spec/` drives every change, and its workflows are the process. Do not restate them
here or work around them. Paths in `spec/AGENTS.md` and its skills are relative to
`spec/`, so run their scripts from there.

Every change goes on a feature branch and into a PR that the maintainer merges, wiki changes
included ([spec conventions](spec/custom/conventions.md)). A branch name your harness requires
replaces `implement/<id>-<slug>`. For a feature or behaviour change, outside contributors open a
GitHub issue first (see [CONTRIBUTING.md](CONTRIBUTING.md)). The maintainer approves their plan
there, and that comment, linked in the PR, is the approval `sys42-implement` asks for.

- **A new idea or changed behaviour** becomes requirements with the [sys42-capture](.claude/skills/sys42-capture/SKILL.md) skill
  (gated by its opening round, see
  [spec/AGENTS.md](spec/AGENTS.md)). Its source goes into `spec/raw/`, which the human owns. Write
  no code for it until the maintainer selects the requirement.
- **Building a requirement** runs the [sys42-implement](.claude/skills/sys42-implement/SKILL.md) skill: readiness, a plan the maintainer approves,
  the `Implements:` trailer, a criterion-by-criterion evidence table, the `delivery` fields and one PR the maintainer merges. Implement only requirements merged to `main`. If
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
   version (`git archive HEAD | tar -x -C <tmp>`, run `scripts/build.sh` there) and the
   new one and compare the two JSON files without `generated` byte for byte
   ([QR-006](spec/wiki/quality-requirements/QR-006-internal-refactors-do-not-change-the-output.md)).
   Differences must be intended. `test/checks/same_data.py json` shows the first place where the
   data differs.
4. **Update the docs and the wiki**: `docs/usage.md`, `languages.md`, `viewer.md`, `agents.md`,
   `quick-start.md` (the README only for the overview), the `AGENTS.md` files if behaviour or
   invariants changed, and on the requirement pages affected child requirements, which
   `sys42-implement` does not cover. A requirement stays a target of its release on the
   [roadmap](spec/wiki/roadmap/) once delivered; its `delivery` field says it is built.
5. **Review in a fresh agent session** (for AI-assisted changes) after rules 1 to 4 (in an
   `implement` run, after its criterion check in step 5) and before the PR. Commit everything
   first, so the diff below holds the whole change. Start a new session, or a subagent that does
   not inherit your conversation (not a fork; in Claude Code, the `reviewer` subagent). Point it at the repository, the diff against the
   freshly fetched base (`git fetch origin main && git diff origin/main...HEAD`, because a local
   `main` may be stale), the requirement pages if any, and this file. Do not hand it your reasoning
   or your evidence table. Ask it for correctness bugs, broken invariants, criteria the
   change does not meet, missing or weakened tests, and stale docs, not style. Fix every finding
   (with a test where it is a bug) or note why not, and run `scripts/check.sh` again. If the fixes
   changed behaviour, review them in a new fresh session, scoped to the fixes: give it the commit
   the last review saw and its findings, and have it read only `git diff <commit>..HEAD`; a
   follow-up does not review the whole branch again. In an `implement` run, if a fix changes
   the approved outcome, ask for renewed approval and update the criterion table first
   (step 4 of `sys42-implement`). Without a way to start a fresh session, say so in the PR instead of
   calling your own review independent.

## How to verify your change

```sh
scripts/check.sh
```

While you work, run only the steps your change touches, e.g. `scripts/check.sh rules ui`
(`scripts/check.sh --list` shows the steps). A step builds what it needs, but runs no other step's
checks, so finish with the whole run. The whole run takes several minutes; run it in the background
with its output in a file and read the failures, not the whole log. It fails without Go, or outside
a Git clone. A check whose toolchain is missing is skipped, not failed, and so is the one that
downloads (set `DEPVIEWER_CHECK_NETWORK=1` to run it), and the run ends with the list of what did
not run: read it before you call a change verified. Toolchains from a version manager (fnm, nvm,
sdkman, asdf) are often not on the `PATH` of a non-interactive agent shell; activate them first,
e.g. `eval "$(fnm env)"`. Only one run per clone: the steps share `build/`, so a second run stops
at once. Agents that work in parallel each use a `git worktree` of their own (`git worktree add
../depviewer-<slug> -b <branch> origin/main`), which also keeps them from switching the branch
under one another. What it checks, CI and the pull-request jobs: [scripts/AGENTS.md](scripts/AGENTS.md).

**For any change to the viewer's behaviour or looks, also open `build/fixture.html` in a browser
and try the feature yourself** ([viewer/AGENTS.md](viewer/AGENTS.md)).

When you change what the scanner emits on purpose, update `test/checks/` in the same commit.
When you fix a scanner bug, add the case to the fixture and a check that fails without your fix
(`check.sh` must have failed before the fix; confirm it).

## Adding a language

Every language is an extractor in `extractors/`. To add one, follow
[extractors/AGENTS.md](extractors/AGENTS.md): the steps, the places that list languages by hand, and
what the Go extractor's reviews taught.

## Invariants that are easy to break

Each area's `AGENTS.md` lists its own. The ones a change anywhere can break:

- **Persisted view keys** (`R:<module>`, `P:<module>:<package>`, `F:<module>:<path>`, `X`,
  `XP:<package>`, `XT:<qualified type>`) and the exported view format: changing them silently
  breaks everyone's saved views ([viewer/AGENTS.md](viewer/AGENTS.md)).
- **The model** the core writes and the viewer reads: parents come before children, and edges go
  from the innermost declaring element ([internal/AGENTS.md](internal/AGENTS.md)).
- **Names from scanned code are untrusted**: everything inserted with `innerHTML` goes through
  `esc()`, the core's JSON writer escapes `<`, `>` and `&`, and the GitHub Action keeps them from
  starting workflow commands.
- Without `--trust-project` a scan runs no code of the project
  ([CON-014](spec/wiki/constraints/CON-014-a-scan-runs-no-code-of-the-scanned-project.md)).

## Conventions

- Prefer small, focused changes; match the surrounding style; no new tooling or dependencies
  without asking the maintainer first.
- A file you write by hand has at most 500 lines ([QR-013](spec/wiki/quality-requirements/QR-013-hand-written-files-have-at-most-500-lines.md)).
  Split a file before it grows past that. A file in `test/checks/oversized.txt` may not grow: when
  you change it, move code out, and take it off the list once it has at most 500 lines.
- Do not commit generated output (`build/`, `deps.html`, `*.json` from scans) or data scanned from
  projects you do not own — the model contains their class and method names.
- Agent guidance for one area goes into that area's `AGENTS.md` (with a `CLAUDE.md` that imports
  it); this file keeps what most tasks need and points to the rest.

## Commits and pull requests

- One logical change per commit, imperative subject line, body explains *why*. A commit of a
  `sys42-*` skill run starts its subject with the operation, as the skill says
  (`Capture: …`, `Implement: FR-NNN …`, `Inspect: …`, `Resolve: …`, `Sync: …`).
- Disclose AI assistance with a trailer, e.g. `Co-Authored-By: <Model name> <noreply@…>` or
  `Assisted-by: <tool>` — see CONTRIBUTING.md.
- PR description: what changed, why, how it was verified (paste the `check.sh` result; say what you
  tried by hand in the browser and what you did not), and the fresh-session review: each finding
  and whether it was fixed or why not. For a requirement, it also holds what `sys42-implement`
  asks for (the approved plan and the criterion table).
