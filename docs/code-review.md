# Code review

For teams that run [`check`](usage.md#checking-the-architecture) in CI. In code review, only the
violations a change adds matter, shown where the change is. `check` writes SARIF, which code-review
tools such as GitHub code scanning show as annotations, and it can report only what the changed
files cause.

## SARIF

`depviewer check --format sarif` prints SARIF 2.1.0 with one result per violation, at the file and
line of the text report. A rule has the id `<view>/<rule>`, with a `/` or `%` in either id escaped
as `%2F` or `%25`, and the description that
[`describe`](usage.md#describing-the-architecture) prints for it. A result names its rule, its level
(`error` or `warning`), a message like the text report's header and the violation's fingerprint in
`fingerprints`. With a [baseline](usage.md#baseline), each result has `baselineState`: `new`, or
`unchanged` for a violation in the baseline, which also gets a suppression and the level `note`.
Its severity stays in `properties`. Without `--baseline`, results have no `baselineState`. GitHub shows a result only with a file and a line, so a violation
without a line is at line 1 of its file, and one without a file, such as an ungrouped external, at
line 1 of the architecture file. GitHub code scanning does not use the fingerprint: it tells alerts
apart by their rule and a hash of the line's text. So two violations of one rule at one line show as
one alert, and an alert follows the text of its line, not the violation. A result in the baseline
stays an open alert, of severity note: GitHub does not close it for its suppression. GitHub rejects a report with more than 25,000
results and shows the 5,000 most severe, so the baseline's notes come after new errors and
warnings. For a baseline above 25,000 violations, check parts of the project in separate jobs, each
with its own `category`.

When `check` scans, a path is relative to the current folder: the module's folder and the file's
path in it. GitHub needs paths relative to the repository's top folder, so run `check` there. With
`--model`, a path is the model's, relative to the module's folder, which is only right for a project
whose module is the repository's top folder.

```sh
depviewer check --format sarif --baseline baseline.json . > depviewer.sarif
```

## Only what a change touches

`--changed <file>` reads a list of changed files, one path per line, relative to the current folder
or absolute (a line in double quotes, as `git diff` writes a path with unusual characters, is
unquoted), and reports only the violations whose source is in one of them: the source of a rule
between groups, any reference of a cycle, or an ungrouped element or a file below it that the rule
checks (a test file only with `"tests": true`). A cycle is reported at its first reference from a
listed file, and an ungrouped element at its first listed file. The exit code counts only the
violations reported, but `resolved` names only baseline entries that no violation of the whole model
has, and `--out` embeds all violations. The scan still reads the whole project, because a file's
dependencies need all of it.

A change can also cause violations whose source is in no listed file, and `--changed` does not
report them: a change to the architecture file, a class moved into another group that makes its
unchanged callers break a rule, or a new ungrouped external. Check the whole project as well, for
example on every push to the main branch.

When `check` scans, a listed path names a file when it is the file's path relative to the current
folder, as SARIF names it. In a subfolder of the repository, list the files with
`git diff --name-only --relative`. With `--model`, the core does not know the module folders, so a
path also names a file when it ends with `/` and the model's path. Then a list from the repository's
top folder works too, but a file at the same path in another module also matches. The model has
one module per name, so a file of modules of one name is listed when it is listed in any of their
folders, and SARIF names it in the first folder that has it.

A list that holds no file reports no violation, and `check` says so on stderr. Write the list to a
file first, so that a `git diff` that fails, for example without the base branch in a shallow CI
checkout, stops the job instead of passing it:

```sh
git diff --name-only origin/main...HEAD > changed.txt
depviewer check --changed changed.txt .
```

## The GitHub Action

The repository is a GitHub Action. It installs a release binary, runs `check --format sarif` and
uploads the report to GitHub code scanning, which shows the violations as annotations on the pull
request. The step fails like `check`: exit code 1 fails it, warnings only with `fail-on: warning`. A scan
that [skipped code](incomplete-results.md) fails it too, unless you set `allow-incomplete: true`. Install the
toolchain of every language you scan.
It needs a release newer than v0.2.0, which has no SARIF yet.

```yaml
name: architecture
on:
  pull_request:
  push:
    branches: [main]
permissions:
  contents: read
  security-events: write   # the upload to code scanning
  actions: read            # the upload, for a private repository only
jobs:
  depviewer:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v5
      - uses: actions/setup-java@v5   # the toolchain of the project's language
        with:
          distribution: temurin
          java-version: "17"
      - uses: flbaue/depviewer@v1.2.3
        with:
          version: v1.2.3
          baseline: baseline.json
```

A runner has no Kotlin compiler in the cache of Gradle or Maven. For Kotlin code, build the project in a step
before, restore that cache, or set `DEPVIEWER_KOTLIN` ([which compiler](languages.md#kotlin)). Otherwise the scan
takes the `kotlinc` on the `PATH`. GitHub's Ubuntu image has one, whose version changes with the image and need not
be the project's. Without a supported one the step fails, because the scan skipped code.

Use the trigger `pull_request`, never `pull_request_target`: a scan can run code of the project, such
as an annotation processor ([what a scan runs](usage.md#what-a-scan-runs)), and `pull_request_target`
gives a fork's code the repository's secrets.

| Input | Meaning |
|---|---|
| `version` | The release to install, a tag such as `v1.2.3` or `latest` (default). Pin it to the tag of the action. |
| `binary` | A depviewer binary to run instead of installing a release. |
| `projects` | The project folders, separated by spaces (default `.`). |
| `rules` | The architecture file (default `architecture.json` in the first project folder). |
| `baseline` | The baseline file, committed in the repository. |
| `fail-on` | `error` (default), `warning` or `never`. |
| `allow-incomplete` | `true`: accept a scan that skipped code. Default `false`. |
| `changed-only` | `true`: on a pull request, `--changed` with the files the pull request changes. Default `false`. |
| `args` | More options for `check`, separated by spaces, such as `--no-tests`. |
| `upload` | `true` (default): upload to code scanning. `false`: the action writes the annotations itself as workflow commands. |
| `category` | The code scanning category (default `depviewer`). |

The outputs are `sarif`, the path of the report, and `exit-code`. After invalid input `sarif` is empty.
The step's log lists the gaps of the scan and every violation, also when the upload fails. A report of a
scan that skipped code is never uploaded, because GitHub would show the alerts of that code as fixed.
The action then writes the annotations itself. The list and the annotations need `jq` on the runner, which
GitHub's hosted runners have. Names from the scanned code cannot start a workflow command: the action stops the
commands while it prints the scan's messages and the list, and escapes the values of its
annotations. A problem matcher that an earlier step registered, such as the ESLint matcher of
`actions/setup-node`, still reads every line, so a file named like that tool's output can add an
annotation. If pull requests come from people you do not trust, remove such a matcher before the
action, e.g. with `echo "::remove-matcher owner=eslint-compact::"`.

Code scanning is free for public repositories. A private one needs GitHub Code Security; without
it, set `upload: false`. The action then writes an annotation per violation not in the baseline,
and GitHub shows at most 10 error and 10 warning annotations of a step on the pull request.

GitHub shows a result on the pull request only when its line is one the pull request adds or
changes, so a cycle whose first reference is elsewhere shows in the repository's code scanning
alerts instead. With the upload, leave `changed-only` off: code scanning compares the whole report
with the one of the base branch, so a report of only the changed files makes the alerts of the
other files look fixed. The action warns when both are on.

### A job that runs depviewer itself

GitHub reads a line that starts with `::` as a command, also after spaces. A line of the text of `check`
and `query` can start with a path, so a file in a folder named `::error::x` could start one. It also reads
older commands, which start with `##[`, anywhere in a line. A line break in
a name cannot start one: it is a space in depviewer's text output. If pull requests come from people you do not trust, stop the
commands while depviewer runs, with a token that nobody can guess:

```sh
token=$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n')
echo "::stop-commands::$token"
code=0; depviewer check . 2>&1 || code=$?
echo "::$token::"
exit $code
```
