# Usage

New to depviewer? Start with the [quick start](quick-start.md). This page is the reference for the
command line and the files it writes. AI agents: [using depviewer from an AI agent](agents.md).

What do you want to do?

- [Scan a project and open the viewer](#scan-a-project)
- [Check the code against my architecture rules](#checking-the-architecture), also [in CI](#baseline)
- [Show violations on pull requests](code-review.md), with the [GitHub Action](code-review.md#the-github-action)
- [Read the architecture rules in a few lines](#describing-the-architecture)
- [Ask a question about dependencies](#querying-dependencies), also whether a new one is allowed
- [Give an AI agent the check and the queries as MCP tools](agents.md#mcp)
- [Know which folders and languages a scan covers](#what-gets-scanned)
- [Resolve Java library types](#libraries-and-the-classpath-java-kotlin)

## Scan a project

```sh
depviewer [options] <project-or-source-dir>...
```

Two examples:

```sh
depviewer -o myproject.html path/to/project
depviewer --no-tests --title "Shop backend" .
```

Without a folder, the scan reads the current folder. Each language needs its toolchain
(see [languages](languages.md)); a language whose toolchain is missing is skipped with a note.

| Option | Meaning |
|---|---|
| `-o`, `--out <file>` | Output file. `.html` or `.htm` (default `deps.html`): the viewer with the data embedded. `.json`: the data only. The extension may be in any case; any other exits 2. |
| `--no-tests` | Leave out test sources. |
| `--exclude <glob>` | Leave out matching files and folders, repeatable. `*` within one segment, `**` across folders. Relative to each scanned folder, never absolute; a leading `./` and a trailing `/` are dropped. The `"exclude"` list of the `--views` file adds to it, else that of `architecture.json` in the first folder, of which nothing else is read (unusable: a warning). |
| `--title <text>` | Title shown in the viewer. Saved views are stored per title in the browser. |
| `--views <file>` | Embed group views exported from the viewer (*⋯ › Export views*) or an architecture file. The scanner resolves its patterns and rules, so the viewer shows the same groups and violations as `check`. |
| `--cp <classpath>` | Extra classpath for resolving Java/Kotlin library types. |
| `--classes` | Also read the compiled classes of a build for the Java/Kotlin dependencies they hold (see [below](#compiled-classes-java-kotlin)). |
| `--trust-project` | Let code of the project run: its own toolchains, javac's annotation processors and Go's cgo (see [below](#trusting-the-project)). |
| `--template <file>` | Viewer template, one HTML file with the two markers (default: the parts in `DEPVIEWER_HOME/viewer/`, or the binary's own). |
| `-h`, `--help` | Show the commands, the options, the exit codes and links to these docs. `check --help`, `query --help`, `describe --help` and `mcp --help` show the page of that command. |

| Exit code | Meaning |
|---|---|
| 0 | The file was written. |
| 1 | The scan failed: the jvm extractor failed or no JDK was found for Java and Kotlin, no source files were found, or the output file cannot be written (`cannot write <file>: <reason>`). |
| 2 | Invalid arguments: an unknown option, an option without its value, an output name with another extension, a `--views` or `--template` file that does not exist, a later folder that does not exist, or a first argument that is not `check`, `query`, `describe`, `mcp` or a folder (`unknown command "<argument>"`). A command wins over a folder of the same name: scan such a folder as `./mcp`. |

### The release binary and a clone

`depviewer` means the binary from a [release](https://github.com/flbaue/depviewer/releases) (see the
[quick start](quick-start.md#1-what-you-need)). It needs no JDK of its own. `depviewer --version`
prints its release, e.g. `v1.2.3`, or `dev (<commit>)` for a build from a clone
(`scripts/build.sh`, see [build it yourself](quick-start.md#build-it-yourself)).

The binary carries the viewer and the extractors inside. On first use it unpacks them into
`depviewer/<hash>/` in the user cache folder (`~/.cache` or `$XDG_CACHE_HOME` on Linux,
`~/Library/Caches` on macOS, `%LocalAppData%` on Windows), one folder per release or build. There it installs
the pinned TypeScript with `npm ci` when no other TypeScript is found, and the Dart extractor's
packages with `dart pub get`, once each, from the npm and pub registries. The Go extractor is
compiled with the chosen `go` into `depviewer/go/<extractor>-<go>-<hash>/` in the same cache folder,
once per extractor and Go version; its `x/tools` is vendored, so it needs no download. Old folders are
not removed: delete them by hand after an update.

To work on a clone without building again after each change to `viewer/` or the TypeScript, Dart
and Go extractors, run `scripts/build.sh` once and then a plain build with the clone as its home:

```sh
go build -o build/depviewer-go ./cmd/depviewer
DEPVIEWER_HOME=. build/depviewer-go ...
```

It uses the jar `scripts/build.sh` wrote, `build/depviewer.jar`, unless `DEPVIEWER_JVM_EXTRACTOR`
names another one, so after a change to `extractors/jvm/` run `scripts/build.sh` again, or point
`DEPVIEWER_JVM_EXTRACTOR` at classes you compile yourself.

### Environment variables

Each resource can come from elsewhere, and then the embedded one is not used:

| Variable | Meaning |
|---|---|
| `DEPVIEWER_HOME` | A depviewer folder, e.g. a clone: takes its viewer and extractors, and `build/depviewer.jar` as the jvm extractor, instead of the binary's. |
| `DEPVIEWER_JVM_EXTRACTOR` | A jar or a classes folder: the Java and Kotlin extractor instead of the binary's. |
| `DEPVIEWER_JAVA` | The `java` to use. Without it, the JDK is chosen from the `java` on the `PATH` and `$JAVA_HOME/bin/java`, in this order ([languages](languages.md)). |
| `DEPVIEWER_JAVA_OPTS` | Options for that JDK, such as `-Xmx4g`. |

## Checking the architecture

```sh
depviewer check [--rules <file>] [--view <id>] (<project-dir>... | --model deps.json)
                  [--format text|json|sarif] [--out <file>] [--baseline <file>] [--update-baseline]
                  [--before <file>] [--changed <file>] [--fail-on error|warning|never]
                  [--cp <classpath>] [--classes] [--trust-project] [--no-tests] [--title <text>] [--exclude <glob>]...
```

`check` reads an architecture file: the views file the viewer exports, with `match` patterns and
`rules`. It scans the project directories first, then reports every rule violation. In CI, combine
it with a [baseline](#baseline) so only new violations fail the build.

Without `--rules` it reads `architecture.json` from the first project directory. With `--model` you
must pass `--rules`, and no language toolchain is needed. The file is plain JSON, without comments.
`version` is optional (missing means 1). Fields depviewer does not know are ignored.

Without `--view` it checks every view that has rules. A file without rules prints `no rules` and
exits 0. Without `--model`, `check` uses the scan options `--cp`, `--classes`, `--trust-project`,
`--no-tests`, `--title` and `--exclude` (the architecture file's `"exclude"` list adds to it).

| Option | Meaning |
|---|---|
| `--rules <file>` | The architecture file to check against. |
| `--view <id>` | Check only this view. |
| `--format json` | Print the JSON report instead of text. Overlap warnings then go to stderr. |
| `--format sarif` | Print the report as SARIF 2.1.0 for code review (see [code review](code-review.md#sarif)). Overlap warnings then go to stderr. |
| `--out <file>` | Also write the viewer (`.html` or `.htm`, in any case; any other name exits 2), with the view's pattern assignments and violations embedded. |
| `--baseline <file>` | Accept the violations listed in this file (see [below](#baseline)). |
| `--update-baseline` | Write all current violations to the `--baseline` file and exit 0. |
| `--before <file>` | A model from before the change (`-o <file>.json`): each reference of a `no-cycles` violation says whether it is new (see [below](#a-grown-cycle)). |
| `--changed <file>` | Report only the violations whose source is in a file listed in `<file>`, one path per line; `-` reads stdin (see [code review](code-review.md#only-what-a-change-touches)). Not with `--update-baseline`. |
| `--fail-on <level>` | Which violations fail the check: `error` (default), `warning` (errors and warnings) or `never`. |
| `--cp`, `--classes`, `--trust-project`, `--no-tests`, `--title`, `--exclude` | The scan options, as above. |

| Exit code | Meaning |
|---|---|
| 0 | No failing violations. |
| 1 | Failing violations. |
| 2 | The scan failed, e.g. the jvm extractor (Java and Kotlin) could not run; or invalid arguments, architecture file or model, for example a missing file, an unknown `version`, an unknown rule kind, a rule naming a group that does not exist, two views with one id, a view with rules but no id, a `|` in the id of a rule or of a view with rules, a group with the id `""`, or a `--model` that is not a depviewer model (for example a node whose `q` is not a string, an `edgeKinds` entry that is not a string or appears twice, or a file node whose `path` is not a non-empty string). |

### Selectors

A group can select its elements by pattern instead of by hand. `match` lists selectors
`<kind>:<pattern>`:

```json
{ "id": "dom", "name": "Domain",
  "match": ["package:com.example.domain.**", "type:**Repository@interface", "!type:**Test"] }
```

| Kind | Selects | Separator |
|---|---|---|
| `module:` | modules by name | `.` (`module:github.com/acme/*` selects `github.com/acme/shop`) |
| `package:` | packages by full name | `.`, or `/` for folder-based packages (TypeScript, Dart, Go) |
| `path:` | files by path inside their module | `/` |
| `type:` | types by qualified name; `@<kind>` (e.g. `@interface`) also checks the kind | `.` |
| `ext:` | external packages and types | `.` |

`*` matches within one segment, `**` across any number of segments, including none:
`package:com.example.domain.**` selects `com.example.domain` and every package below it. A leading
`!` removes what an earlier selector of the same group selected; selectors apply in order. A
TypeScript or Dart type is named `<path>#<Name>`, so select it with `type:**Name`; a Go type is
named `<import path>.<Name>`, so select it with `type:**.Name`. An unknown kind,
an unknown `@<kind>` or `@` on any other kind than `type:` is rejected with exit code 2.

### Which group an element is in

For each element, the group is decided in this order:

1. its own entry in `assign`,
2. the first group, in the order of `groups`, whose `match` selects it,
3. the group of its nearest ancestor, decided the same way.

An element that a group removes with `!` never gets that group from an ancestor either. It takes the
group of the next ancestor above, or stays ungrouped. Members always go with their type. A type can
be assigned on its own with a `type:` selector or the key `T:<module>:<qualified name>`. `check` uses
these, but the viewer places types with their file.

`check` warns when two groups' patterns select the same element, and when an element's pattern
overrides another group that the element would get from an ancestor's pattern. A subgroup refining
the group it is nested in is not an overlap. Warnings do not change the exit code:

```
warning  overlap  T:fixture:com.example.infra.InMemoryOrderRepository  selected by dom and by infra through F:fixture:src/main/java/com/example/infra/InMemoryOrderRepository.java, goes to dom (view layers)
```

### Rules

Each view may list rules. Every rule has an `id`, unique in its view, and a `kind`:

```json
"rules": [
  { "id": "layering", "kind": "layers", "order": ["app", "infra", "svc", "dom"] },
  { "id": "domain-pure", "kind": "allow-only", "from": "dom", "to": ["dom", "ext:java.**"],
    "description": "The domain only uses itself and the JDK." },
  { "id": "no-pkg-cycles", "kind": "no-cycles", "level": "package" }
]
```

| Kind | Fields | Violation |
|---|---|---|
| `layers` | `order` (groups, top to bottom), `strict` (default `false`) | a dependency from a lower layer to a higher one; with `strict`, also one that skips a layer |
| `forbid` | `from`, `to` | any dependency from `from` to `to` |
| `allow-only` | `from`, `to` | a dependency from `from` to anything not in `to`, ungrouped code and externals included |
| `independent` | `groups` | any dependency between two of the listed groups |
| `no-cycles` | `level` (`package`, `file` or `type`), `within` (a group, optional) | each cycle at that level, with its members and the references between them |
| `no-ungrouped` | `scope` (a selector, optional) | each topmost element in scope with code below it and nothing in a group |

`from` and `to` take a group id or an `ext:` selector, or an array of them. A group stands for
itself and its subgroups, and a dependency inside one group never breaks a rule between groups.
Ungrouped code is only checked by `allow-only`, `no-cycles` and `no-ungrouped`. Packages at
`no-cycles` level are the package a file is in, and at `type` level a nested type and the type
around it are not a cycle.

All rules also take `severity` (`error`, the default, or `warning`), `description`, `tests`
(default `false`: references from or to test sources are not checked) and `edgeKinds` (the
dependency kinds the rule looks at, default all: `uses`, `extends`, `implements`, `call`, `new`,
`access`).

### Reports

The text report has one violation per rule and pair of innermost elements, sorted by file and line,
with all its lines after the path, then one line per reference with its kind. Files are named by
their path. A use of a type and a call of one of its members from the same element are one
violation, at the member:

```
src/main/java/com/example/domain/Order.java:25  error  layering  dom -> svc
    com.example.domain.Order.total() -> com.example.service.PriceCalculator.gross(double) (call)
    com.example.domain.Order.total() -> com.example.service.PriceCalculator (uses)
errors: 3, warnings: 0, baselined: 0, resolved: 0, overlaps: 0
```

`--format json` prints `format: 1`, the model's `title`, `generated` and `analysis` (which tool
analysed each language, see [What gets scanned](#what-gets-scanned)), a `summary` with the counts
`error`, `warning`, `baselined`, `resolved` and `overlaps`, the `violations` and the `resolved`
fingerprints. A violation has `rule`, `view`, `severity`, `kind` (the rule's kind), `from` and `to`
(`key`, `q`, `path`, `group`), `lines`, `count`, `exact`, `baselined`, `fingerprint` and `refs`
(one per reference: `kind`, `lines`, `count`, `to` when it is not the violation's `to`, and with
`--before` `new`, see [a grown cycle](#a-grown-cycle)). A
`no-cycles` violation has `members` instead of `from` and `to`, and its `refs` name `from`, `to` and
`path`. A `no-ungrouped` violation has only `from`.

`exact` comes from the `analysis` entry of the source's language and module. It is `false` for
violations from Kotlin code, which is resolved by name: such a violation can be wrong. It still
fails the check. Accept a wrong one into the baseline, or give the rule `"severity": "warning"`.

### A grown cycle

A change that adds a dependency to an existing cycle can pull more elements into it. The cycle then
gets a new fingerprint, and its `refs` list every dependency of the cycle, old and new. With
`--before <file>`, a model written before the change, each reference of a `no-cycles` violation
says whether it is new: in JSON `"new": true` or `false`, in text `new` at the end of its line. A
reference is old when the earlier model has a dependency between the same two elements with the
same kind; its lines do not count, because a change moves the lines below it. Without `--before`,
references have no `new`.

```
src/main/java/com/example/domain/Order.java:25  error  no-pkg-cycles  cycle com.example.domain, com.example.infra, com.example.service
    ...
    com.example.service.OrderService.place(String) -> com.example.infra.InMemoryOrderRepository.save(Order) (call)  src/main/java/com/example/service/OrderService.java:21  new
```

### Baseline

A baseline lets a project adopt `check` without fixing every old violation first: only new ones
fail. A fingerprint is the view, the rule and the two elements (or the cycle's members, or the
ungrouped element), without lines or dependency kinds, so it stays the same when code moves within a
file. An element is named by its view key, which includes the module, and a member by its type's
key and its name:

```
layers|layering|T:fixture:com.example.domain.Order#total()|T:fixture:com.example.service.PriceCalculator#gross(double)
```

`--update-baseline --baseline baseline.json` writes the fingerprints of all current violations,
sorted, as one JSON array to commit. With `--baseline baseline.json`, the violations in it are
reported as `baselined` and never fail the check. Entries that no longer occur are reported as
`resolved`: run `--update-baseline` again to drop them, so the baseline only shrinks. One baseline
file can hold all views: with `--view`, entries of the other views are kept and never reported as
`resolved`.

## Describing the architecture

```sh
depviewer describe [--rules <file>] [--view <id>] [<project-dir>]
```

`describe` prints the groups and rules of an architecture file as short text, for a reader who
needs the intended architecture without reading its JSON: an AI agent before it plans a change, or
a reviewer. It reads `--rules`, else `architecture.json` in the project folder, else in the current
folder, and needs no scan and no toolchain. `--view <id>` describes only that view.

For each view it lists the groups, each below its parent, with the patterns and the number of
elements assigned by hand that put code in it. Then each rule in words, with the settings that
differ from the defaults (`warning`, `test code too`, `only <kinds>`) and its `description`:

```
$ depviewer describe --rules test/fixture-architecture.json
test/fixture-architecture.json, view layers (Layers)
Groups, with what puts code in them:
  app (Application): package:com.example.app.**, 1 element by hand
  core (Core)
    svc (Service): package:com.example.service.**
    dom (Domain): package:com.example.domain.**, type:**Repository@interface
  infra (Infrastructure): path:**/infra/**
Rules:
  layering (layers): app > infra > svc > dom, no layer may depend on a layer above it
  domain-pure (allow-only): dom may depend only on dom, ext:java.**. The domain only uses itself and the JDK.
  no-pkg-cycles (no-cycles): no cycle between packages
```

A group's patterns are the selectors of its `match` ([selectors](#selectors)); which group an
element ends up in follows [the precedence above](#which-group-an-element-is-in). Exit codes: 0
when the text was printed, 2 on invalid arguments or an invalid architecture file.

## Querying dependencies

```sh
depviewer query dependents <selector> (<project-dir>... | --model deps.json)
depviewer query dependencies <selector> ...
depviewer query path <a> <b> ...
depviewer query cycles [--level package|file|type] ...
depviewer query allowed <a> <b> [--rules <file>] [--view <id>] ...
```

`query` answers from a scan, with the scan options `--cp`, `--classes`, `--trust-project`,
`--no-tests`, `--title` and `--exclude`, or from a saved model, where `--no-tests` leaves out what only test code
makes (test files, packages of them, externals only tests use) and the other scan options exit 2. Every command accepts
`--rules` (`allowed`: the rules; others: only its `"exclude"` list); without it, `architecture.json` is read for
`"exclude"` (missing: silent, unreadable: warning; explicit unreadable `--rules`: exit 2). Elements are named by
[selectors](#selectors) (no `!`).

Five commands:

- `dependents`: the elements that depend on the selected ones.
- `dependencies`: the elements the selected ones depend on, externals and `(unresolved)` included.
- `path`: one shortest chain of dependencies from any element `<a>` selects to any element `<b>`
  selects. The same input always gives the same chain. The chain may pass back through the element
  `<a>` is in, at a coarser level. When everything `<b>` selects is in the element `<a>` is in,
  there is no path.
- `cycles`: one cycle per set of elements that depend on each other, as the `no-cycles` rule finds
  them, at `--level package` (default), `file` or `type`. Test code is included unless `--no-tests`,
  and marked `test`.
- `allowed`: whether a dependency from what `<a>` selects to what `<b>` selects would break a rule
  of the architecture file, before anyone writes it. It reads `--rules`, else `architecture.json`
  in the first project folder (with `--model`, `--rules` is needed), and the rules of every view,
  or of the one `--view` names. A rule between groups breaks when any group of `<a>`'s code and
  any group of `<b>`'s code (or an external of `<b>`) break it, as `check` would find it. A
  `no-cycles` rule breaks when the elements of `<b>` already depend, directly or not, on those of
  `<a>` at the rule's level: the dependency would close or grow a cycle. The dependency has no
  kind yet, so a rule with `edgeKinds` counts too. Test code counts only for a rule with
  `"tests": true`, as in `check`, and `no-ungrouped` never breaks. Both answers exit 0.

A selected package stands for its own files: `package:a.b.**` takes in its subpackages. So a
package with only subpackages, such as `package:com.example`, has no dependents or dependencies of
its own.

The answer is at the selector's level: `module:` at module level, `package:` and `ext:` at package
level, `path:` at file level, `type:` at type level. `path` takes the finer of its two levels.
`--level module|package|file|type` sets it for `dependents`, `dependencies` and `path`. A coarser
level only groups the answer: dependencies still start or end in the selected elements. A file in
the default package counts as its module, a top-level function as its file. An external stays at
package level, at type level it is its type. Dependencies inside the selection are left out. An
element or dependency that comes only from test code is marked `test`: in a path or a cycle, an
element is `test` when it is test code or all its dependencies there are. A dependency from Kotlin
code is marked `by name`. In the text of `path` and `cycles`, a test element is followed by
`(test)`.

```
$ depviewer query path package:com.example.domain package:com.example.service --model deps.json
com.example.domain -> com.example.service
  com.example.domain.Order.total() -> com.example.service.PriceCalculator.gross(double)  call  src/main/java/com/example/domain/Order.java:25
  com.example.domain.Order.total() -> com.example.service.PriceCalculator  uses  src/main/java/com/example/domain/Order.java:25
```

`--format json` prints `format: 1`, the model's `title`, `generated` and `analysis`, the `command`,
its `selectors` and `level`, and the answer: `elements` for `dependents` and `dependencies`, `path`
(the hops in order, each with `from`, `to` and `dependencies`) or `cycles` (each with `members` and
`dependencies`). `allowed` gives `allowed` (true or false) and `rules`: each rule the dependency
would break, with `view`, `rule`, `kind`, `severity`, `edgeKinds` if the rule names them, and
`groups` (each pair as `from` and `to`, a group id, `(ungrouped)` or `(external)`) or, for
`no-cycles`, `members` (the elements of the cycle). An element has `key` (its view key,
`T:<module>:<qualified name>` for a type), `q` (a file's path, as in the report of `check`), `path`,
`kind`, `test` and, in `elements`, its `dependencies`. A dependency has `from` and `to` (`q`,
`path`), `kind`, `lines`, `count`, `exact` and `test`.

Exit codes: 0 when there is an answer, also either answer of `allowed`, 1 when it is empty (no
dependent, no dependency, no path, no cycle), 2 on invalid arguments, model or architecture file, a
failed scan or a selector that selects nothing.

## What gets scanned

Each directory is searched for language markers, skipping `node_modules`, `.dart_tool`, build
output and VCS folders. Inside a Go module only what `go build` ignores is skipped: `vendor/`,
`testdata/`, names that start with `_` or `.` and the folders an `ignore` directive of `go.mod`
names, so a package in `build/` or `out/` is scanned:

| Marker | Language | Module name |
|---|---|---|
| `src/<set>/{java,kotlin}`, such as `src/main/java` | Java / Kotlin | `artifactId` from `pom.xml`, else the folder name; in `android/app` of a Flutter app `android (<name from pubspec.yaml>)`, in another folder below `android/` `<folder> (<name>)` |
| `package.json` | TypeScript / JavaScript | `name` from `package.json`, else the folder name |
| `pubspec.yaml` | Dart | `name` from `pubspec.yaml`, else the folder name |
| `go.mod` | Go | the `module` path in `go.mod` |

`<set>` is any name. A set with `test` or `Test` in its name, such as `test`, `integrationTest` or
`androidTest`, holds test code. Several markers in
one tree (a monorepo, a Flutter app next to a backend) give several modules in one model. A
language whose toolchain is missing is skipped with a note; the others are still scanned. Java and
Kotlin are the exception: if their extractor cannot run, the scan stops with an error. Which
toolchain each language uses is described in [languages](languages.md).

#### Java and Kotlin files outside `src/<set>/{java,kotlin}`

They are scanned too, except the ones in `src/<name>/resources` of a project that has a
`src/<set>/{java,kotlin}` folder. depviewer finds their source roots by the package clauses:

1. A file whose folder ends in its package path gives the folder above that path:
   `tools/gen/src/g/Gen.java` with `package g` gives `tools/gen/src`.
2. Any other file, also one in the default package, joins the nearest root above it.
3. A file with no root above it makes its folder a root.

No root lies above the scanned folder. The module is named after the root's folder, or after the
folder above it when the root is called `src`: here `gen`. Roots with one name are one module. When
two of their files have the same path, the scan keeps the first by sorted path and prints a note. A
note also names each such root in a tree that has `src/<set>/{java,kotlin}` folders. To leave files
out, use `--exclude`.

Up to v0.4 such files were scanned only in a tree without any `src/{main,test}/{java,kotlin}`
folder, as one module named after the scanned folder. If your saved view, architecture file or
baseline names that module, change it by hand: the module in the keys `R:<module>`,
`P:<module>:<package>` and `F:<module>:<path>` (the path is now relative to the new root) and in
`module:<name>` selectors. Write the baseline again with `--update-baseline`.

The model records it in `analysis`, one entry per language and set of modules
([FR-011](../spec/wiki/functional-requirements/FR-011-record-the-provenance-of-every-language-and-module.md)):

```json
{ "language": "typescript", "modules": ["shop-web"], "tool": "typescript", "version": "5.9.3",
  "source": "project", "exact": true,
  "extractor": { "name": "depviewer-typescript-extractor", "version": "1.0.0" } }
```

`source` is `override` (a `DEPVIEWER_<TOOL>` variable), `project` (the project's own, only with
`--trust-project`), `path` or
`pinned` (shipped with depviewer, like the Kotlin parser). Java is analysed by the JDK of the jvm
extractor: `DEPVIEWER_JAVA` (`source: override`), else the `java` on the `PATH` or, failing that,
`$JAVA_HOME/bin/java` (both `source: path`). `exact` is `false` for a language resolved by name
(Kotlin). With `--trust-project` every entry also has `"trusted": true`; without it the field is left
out, and the scan ran no code of the project.

## Libraries and the classpath (Java, Kotlin)

Java references to library types resolve when the jars are on the classpath.
`target/dependency/*.jar`, `lib/` and `libs/` are picked up automatically, so for Maven projects
running `mvn dependency:copy-dependencies` first is enough. A classpath file in `target/classpath.txt`
of a module is read as if passed with `--cp`, so this works too, without copying the jars. For a module
outside `src/<set>/{java,kotlin}`, depviewer also looks in the folder above its `src` and in the scanned
folder:

```sh
mvn dependency:build-classpath -Dmdep.outputFile=target/classpath.txt
```

Its entries are separated by the path separator (`:`, on Windows `;`) or by lines, and a relative entry
is taken from the module's folder. depviewer only reads the file; it runs no build. Otherwise pass
`--cp`.

Without the jars the scan still works: references that cannot be resolved are listed under
*External › (unresolved)* in the viewer, and the scan prints a note with the number of compile
errors. Dependencies between your own classes are still found.

## Trusting the project

By default a scan runs no code of the scanned project, so it is safe on code you have not read, such
as a pull request from a fork: no build tool, no annotation processor and no toolchain from the
project folder, such as `node_modules/typescript` or a Flutter SDK that `.fvm/` or
`.dart_tool/package_config.json` names
([spec](../spec/wiki/constraints/CON-014-a-scan-runs-no-code-of-the-scanned-project.md)).
`--trust-project` lifts that for the scan, `check` and `query`:

- the project's own TypeScript and Flutter SDK are used, as [languages](languages.md) describes;
- javac runs the annotation processors on the classpath, so a call of a getter Lombok generates
  links to its class instead of being unresolved. Generated members stay out of the model, and so
  do classes a processor writes as new files (such as MapStruct's or Dagger's): a reference to one
  is left out;
- Go runs as your environment says: cgo files load with the C compiler (on a `linux/amd64` host, or
  with `GOOS` and `GOARCH` set), a module that needs a newer Go switches to it as `GOTOOLCHAIN`
  allows, and missing modules download. `analysis` names the Go version that loaded each module.

The scan says so on stderr, and every entry of `analysis` records `"trusted": true`. Use it only on
code you trust.

## Compiled classes (Java, Kotlin)

Kotlin is read by name, so a call of an overloaded function links to the first function of that
name, and some calls are missed (see [languages](languages.md#kotlin)). After a build, `--classes`
also reads the compiled classes, where the compiler resolved every call:

```sh
mvn compile            # or: gradle classes
depviewer --classes .
```

It reads `target/classes`, `target/test-classes`, `build/classes/kotlin/{main,test}` and
`build/classes/java/{main,test}` of each module and places each use by its source file and line:
lambdas, companion objects, file facades and default arguments count for the declaration they are
written in. It changes the model in two ways and says how often on stderr: a call linked to the
wrong overload is linked to the overload the compiler chose, and a use between two declarations of
the project that the scan of the sources missed is added. Uses inside one top-level declaration are
not added, because the compiler generates many of them, and uses of libraries stay as the sources
give them. A class whose source file is newer than the class is left out, as its lines would not
match. Code inlined from another file is left out. depviewer only reads the classes; it runs no
build. For Java, which javac already resolves exactly, the classes change nothing
([spec](../spec/wiki/functional-requirements/FR-070-read-dependencies-from-compiled-classes.md)).

## Output

- **`.html`**: one self-contained file with the viewer, the data and (with `--views`) your views.
  It works offline from `file://` and can be shared, attached to tickets or published as a CI
  artifact. It contains your class and member names, so share it like source code. The viewer code
  in it is licensed under the AGPL-3.0-or-later; keep the notice at its top. The license does not
  cover your data in it.
- **`.json`**: the data only. Open it in any viewer depviewer wrote, with *Open…*, by dragging the
  file onto the page, or with `deps.html?data=deps.json` when the viewer is served over HTTP. The
  format is described in [AGENTS.md](../internal/AGENTS.md#data-model-scanner--viewer-contract).

## URL parameters

| Parameter | Meaning |
|---|---|
| `?level=1` … `4` | Open the tree at Packages, Files, Types or Members (default: Files). |
| `?data=<url>` | Load a `.json` file into the viewer (needs HTTP; browsers block it on `file://`). |
