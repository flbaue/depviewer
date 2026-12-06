# Keep files small enough for agents

Source: chat between the maintainer and Claude Code on 2026-12-06. Drafted by the agent at the
maintainer's request, for the maintainer to approve.

## The request

The maintainer wrote: "New requirement: keep files (like check.sh) agent friendly small"

## What the agent found

On `main` at `4bb1f30`, these tracked files have more than 500 lines: `viewer.html` (1241),
`internal/arch/rules.go` (1114), `src/depviewer/KotlinScanner.java` (1086), `scripts/check.sh`
(1064), `internal/toolchain/toolchain_test.go` (862), `LICENSE` (662), `internal/cli/check.go`
(575), `internal/toolchain/toolchain.go` (566), `internal/query/query_test.go` (536),
`spec/_system/log.md` (515), `internal/cli/cli_test.go` (514), `internal/bundle/bundle_test.go`
(503). No wiki page limits the size of a file.

## The maintainer's answers in the grilling

1. A hard limit of 500 lines per file, enforced by `scripts/check.sh`.
2. It covers every tracked text file written and maintained by hand: code, tests, scripts, docs,
   the wiki and the viewer. Out of scope: `LICENSE`, lockfiles, `test/fixture*/`, `spec/raw/`
   and files taken over from elsewhere, such as the systems42 parts of `spec/_system/`. The
   exclusions are one list in the check.
3. The viewer's source is split into parts. The core assembles them into the one HTML file when it
   writes a viewer, so the output stays one self-contained file and no build tool is added.
4. The check starts at once with a list of today's oversized files and their line counts. A listed
   file must not grow, a file leaves the list once it has at most 500 lines, and every other file
   must have at most 500 lines. The requirement is met when the list is empty. Each split is its
   own PR.
5. `spec/_system/log.md` and `spec/_system/index.md` are out of scope: their paths and format belong
   to systems42.
6. Priority should, release m3-agent-interface.
7. `--template <file>` keeps taking one finished HTML file. Without it, the core assembles the
   parts from `DEPVIEWER_HOME` or from the files embedded in a release build.
