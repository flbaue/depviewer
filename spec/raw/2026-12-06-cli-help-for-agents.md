# The CLI should explain itself to an agent

Source: chat between the maintainer and Claude Code on 2026-12-06, during the implementation of
FR-046. Drafted by the agent at the maintainer's request, for the maintainer to approve.

## The question

The maintainer asked: "Is the cli itself agent friendly? Like self explaining?"

## What the agent found

Run on `main` at `ea6ab7d`, with the core built from the clone:

1. `--help` lists the commands, the four `query` commands, the selector kinds and the exit codes of
   `check` and `query`. It does not list the options of `check`: `--format json`, `--baseline`,
   `--update-baseline`, `--fail-on`, `--view` and `--out` appear only in `docs/usage.md`. An agent
   that reads only `--help` does not learn that `check` can print JSON or use a baseline.
2. `check --help`, `query --help` and `query dependents --help` print the same page as `--help`.
   There is no help per command.
3. The help ends with `Docs: docs/quick-start.md, docs/usage.md, docs/languages.md`. These are
   paths in a clone. A user of the release binary has no such folder.
4. The help names the selector kinds, but not `*` and `**`, nor how a key from the report of
   `check` becomes a selector for `query`.
5. `depviewer help` answers `depviewer: not a directory: help` and exits 1, because every first
   argument other than `check` and `query` is taken as a folder to scan. A mistyped command is not
   reported as one.
6. The JSON fields of `check` and `query` are described only in `docs/usage.md`.

What already works: one-line errors that name the command and what is missing (`query: path needs
two selectors`, `check: unknown option --bogus`, `check: no architecture.json in . (pass --rules
<file>)`), fixed exit codes and versioned JSON.

## Proposal

A requirement such as "The CLI explains itself", a sibling of FR-046 under FR-044, with criteria
such as:

- `check --help` lists every option of `check`, and `query --help` every option of `query`.
- An unknown command exits 2 and names the valid ones.
- The help points to documentation a user of the binary can open, for example the repository's
  URL.

## Decision

The maintainer chose to keep FR-046 as a documentation page and to capture the CLI help as a
separate requirement.
