# Use the project's toolchain without asking for trust

Source: chat between the maintainer and Claude Code on 2026-12-23. Drafted by the agent at the maintainer's request.

## The maintainer's reasoning

- Developers run depviewer on their own project, or on one they actively work on. It makes little sense that they do not trust it.
- depviewer is probably used in a builder or QA pipeline to ensure architecture rules, on a developer's machine, or in a dedicated agent environment.
- The project's build toolchain is expected to be present for depviewer to work.

## Considered and dropped

- An `--offline` flag, a command that prepares an offline bundle, and embedding the extractors' last downloads in the binary. An environment that can build the project already has its dependencies and network settings.

## What the maintainer agreed to

1. Remove `--trust-project` and the `trusted` field. Passing the flag gives an error that says it is no longer needed.
2. Replace CON-014 with the rule that depviewer runs where the project builds and uses its toolchain. Document "only scan code you would also build".
3. Change CON-003: depviewer downloads only its own extractor dependencies, and the project's tools follow their own network settings.
4. Bring FR-010, FR-011, FR-105 and FR-109 in line, and state the expected environment: a pipeline, a developer machine or an agent environment that can build the project.

Go follows the environment's settings, cgo included, with no rule of its own.

## What the agent found

- A processor that throws an exception makes the scan with `--trust-project` print `analysis stopped early`, exit 0, report 0 errors and mark Java `exact`.
- With `GOFLAGS=-mod=mod`, a scan with `--trust-project` wrote a `go.sum` into the project folder.
- No build tool was ever run: FR-105 and FR-101 allow it, but the code does not do it.

## Guidance on incomplete results

The maintainer then asked for guidance for users and agents on incomplete results, so they know what happened and how they might solve it.

- FR-145 lists the gaps of a scan, but only in `check` and without a fix. Today the terminal suggests a command for Go and Dart, Java only gets a count of errors, and the JSON reports carry a number without a cause.
- For every gap, depviewer says what happened, what it means for the result and what to try. It suggests commands and never runs them.
- The guidance appears in the terminal, in the JSON of `check` and `query`, in the viewer and in a docs page. Agents are told that an incomplete scan without violations proves nothing.
