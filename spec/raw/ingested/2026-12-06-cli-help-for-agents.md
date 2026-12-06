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

## Misuse

The maintainer then asked how the CLI behaves on misuse. The agent tried about 30 wrong calls on a
copy of the fixture. `check` and `query` reject each one with one line on stderr that names the
problem, exit 2 and write nothing: unknown options and commands, missing values, invalid
`--format` and `--level`, conflicting options, unknown selector kinds, `!` in a query selector, a
selector that selects nothing, missing files, a file that is not a model, an unknown view.

The scan command is weaker:

1. It exits 1 on misuse (`depviewer --bogus`, `depviewer -o`), where `check` and `query` exit 2. An
   agent cannot tell misuse from a failed scan by the exit code.
2. A mistyped command is taken as a folder: `depviewer helpp` gives `not a directory: helpp`.
3. Without arguments it scans the current folder and writes `deps.html` without asking.
4. `query` without `--model` and without folders scans the current folder, and its progress line
   names a temporary file `depviewer-check….json`.
5. `-o` accepts any file name: only `.json` gives JSON, everything else, such as `x.txt` or
   `deps.JSON`, gets the viewer HTML.
6. An output folder that does not exist gives Go's message: `open /nonexistent/dir/x.html: no such
   file or directory`.

The maintainer approved points 1, 2 and 5 as proposed criteria. Point 3 is a design choice: a scan
of `.` is convenient for people.

## Proposal

A requirement such as "The CLI explains itself", a sibling of FR-046 under FR-044, with criteria
such as:

- `check --help` lists every option of `check`, and `query --help` every option of `query`.
- An unknown command exits 2 and names the valid ones.
- The help points to documentation a user of the binary can open, for example the repository's
  URL.
- Misuse of the scan command exits 2, as for `check` and `query`.
- An unknown first argument that is not a folder is reported as an unknown command.
- `-o` with an extension other than `.html` or `.json` exits 2.

## Decision

The maintainer chose to keep FR-046 as a documentation page and to capture the CLI help as a
separate requirement.

## Decisions in the grilling

The maintainer's answers, each to the agent's question:

1. Two requirements: the help under FR-044, the handling of misuse under FR-001.
2. The scan exits 0 when it wrote its file, 1 when the scan failed (no source files included), 2 on
   invalid arguments.
3. `-o` takes `.html`, `.htm` and `.json` in any case. Any other name exits 2.
4. An unknown command exits 2 with `unknown command "<argument>" (check, query, or a folder to
   scan)`, without a suggestion.
5. `check --out` takes `.html` and `.htm` in any case. Any other name exits 2.
6. The progress lines of `check` and `query` name no temporary file. An output file that cannot be
   written exits 1 with `cannot write <file>: <reason>`. Without arguments the scan still reads the
   current folder.
7. `--help` is a short overview. `check --help` and `query --help` list every option of their
   command. There is no `help` command.
8. A release build links the docs at its own tag, a build from a clone names the local files.
9. `query --help` explains `*`, `**` and how a view key becomes a selector. The JSON fields stay in
   the docs.
10. The overview links `docs/agents.md`.
11. Both requirements are Should, on `m3-agent-interface`, before the MCP server.
