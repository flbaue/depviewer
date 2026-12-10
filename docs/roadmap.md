# Roadmap

What depviewer does today and what comes next. The source of truth is the spec: every item below
is a functional requirement in the [spec wiki](../spec/README.md). An entry of its
[roadmap](../spec/wiki/roadmap/) places each requirement in a release, and a feature is in the
releases of its requirements. The roadmap starts with m6: what shipped before is on no entry. A
requirement that is not built and on no entry is unscheduled. The releases after the current one are plans, not promises: their content and order
can change. Nothing on this page changes the spec; it only restates it in plain words.

## Shipped

depviewer today scans a Java, Kotlin, TypeScript/JavaScript, Dart or Go project into one model and
writes it as one self-contained HTML file. The viewer shows the code as a collapsible
module › package › file › type › member tree with every dependency as an arc, orders siblings by
their dependencies, highlights cycles, and lets you draw your architecture as views and groups.
The architecture file declares views, groups, patterns and rules next to the code; the `check`
command reports rule violations on the command line and in CI, with a baseline for existing
violations, and the `query` command answers questions about dependencies for humans and AI agents.
For AI agents, `describe` prints the architecture in a few lines, `query allowed` says whether a
dependency may be written before it is, `check --before` marks the dependencies a change added to a
cycle, `docs/agents.md` gives hooks and a skill to copy, and `depviewer mcp` serves all of it over
MCP. For code review, `check` writes SARIF, can report only what the changed files cause, and a
GitHub Action runs it and shows the violations on the pull request. The scanner core is one Go
binary that runs each language's own toolchain and skips a language whose toolchain is missing. A
scan runs no code of the project unless you pass `--trust-project`; it keeps Java classes with the
same name in different modules apart, reads the classpath file a build wrote and, with `--classes`,
the compiled classes, and names the Android modules of a Flutter app after the app, with saved views
carried over. A clone
[builds depviewer like a release](../spec/wiki/functional-requirements/FR-108-build-depviewer-from-a-clone-like-a-release.md)
with `scripts/build.sh`, also without a JDK. The
74 delivered requirements are the
[functional requirements](../spec/wiki/functional-requirements/) with `delivery: implemented` or
`outdated`.

## Next releases

The releases are numbered in the order the maintainer plans to build them.

### m6: easy start

Starting and maintaining the architecture file gets easy: depviewer
[proposes a draft architecture file](../spec/wiki/functional-requirements/FR-085-propose-a-draft-architecture-file.md)
from the scanned code, the file is
[validated against a JSON Schema](../spec/wiki/functional-requirements/FR-086-validate-the-architecture-file-with-a-json-schema.md),
the viewer [guides first-time users](../spec/wiki/functional-requirements/FR-094-guide-first-time-users-in-the-viewer.md),
and patterns and rules can be
[edited in the viewer](../spec/wiki/functional-requirements/FR-087-edit-patterns-and-rules-in-the-viewer.md).

### m7: more languages

The extractors grow from name-based Kotlin to real compilers and to new languages:
[Kotlin through the Kotlin compiler](../spec/wiki/functional-requirements/FR-052-analyse-kotlin-with-the-kotlin-compiler.md),
then [C#](../spec/wiki/functional-requirements/FR-054-analyse-c.md),
[Python](../spec/wiki/functional-requirements/FR-055-analyse-python.md) and
[Swift](../spec/wiki/functional-requirements/FR-056-analyse-swift.md), under the goal to
[analyse more languages](../spec/wiki/functional-requirements/FR-051-analyse-more-languages.md).

### m8: explore and share

The picture outgrows the tree:
[the viewer's state travels in a link](../spec/wiki/functional-requirements/FR-090-share-the-viewers-state-as-a-link.md),
[a reference opens in the IDE](../spec/wiki/functional-requirements/FR-092-open-a-reference-in-the-ide.md),
[an overview shows the whole structure](../spec/wiki/functional-requirements/FR-089-show-an-overview-of-the-whole-structure.md),
[the picture exports as an image](../spec/wiki/functional-requirements/FR-091-export-the-picture-as-an-image.md),
[moving an element shows its effect](../spec/wiki/functional-requirements/FR-093-try-moving-an-element-and-see-the-effect.md)
and [a call on an interface follows to its implementations](../spec/wiki/functional-requirements/FR-104-follow-calls-on-interfaces-to-their-implementations.md).

### m9: build and speed

depviewer compares declared with used module dependencies and gets faster on repeated scans:
[it reads the declared module dependencies from the build files](../spec/wiki/functional-requirements/FR-101-read-declared-module-dependencies-from-build-files.md),
[shows the undeclared and unused ones](../spec/wiki/functional-requirements/FR-102-show-undeclared-and-unused-module-dependencies.md)
and [checks module dependencies against the build files](../spec/wiki/functional-requirements/FR-103-check-module-dependencies-against-the-build-files.md).
Scans [reuse the results of unchanged files](../spec/wiki/functional-requirements/FR-096-reuse-the-results-of-unchanged-files.md),
[rescan when files change](../spec/wiki/functional-requirements/FR-097-rescan-when-files-change.md)
and [remove old cache folders](../spec/wiki/functional-requirements/FR-098-remove-old-cache-folders.md),
so the [scan loop stays short](../spec/wiki/functional-requirements/FR-095-keep-the-scan-loop-short.md).

## Ideas, not plans

These are unscheduled because it is not yet clear they should be built:
[measure and compare structure over time](../spec/wiki/functional-requirements/FR-057-measure-and-compare-structure-over-time.md),
[structure metrics and trends](../spec/wiki/functional-requirements/FR-058-compute-structure-metrics-and-trends.md)
and [a diff of two scans or branches](../spec/wiki/functional-requirements/FR-059-diff-two-scans-or-branches.md).
Three newer requirements have no release yet either:
[summarise dependencies between elements](../spec/wiki/functional-requirements/FR-113-summarise-dependencies-between-elements.md),
[show cycles in short](../spec/wiki/functional-requirements/FR-114-show-cycles-in-short.md)
and [summarise the violations by rule](../spec/wiki/functional-requirements/FR-115-summarise-the-violations-by-rule.md).
