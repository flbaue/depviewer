# The scanner core

This file is for AI agents and extends the [AGENTS.md](../AGENTS.md) at the root, whose workflow,
rules and invariants still apply. Paths in code spans are relative to the repository root unless a list names the files of one folder; links are relative to this file.

**The scanner core** ([BB-016](../spec/wiki/building-blocks/BB-016-go-scanner-core.md)), in Go, which replaced the Java core ([FR-071](../spec/wiki/functional-requirements/FR-071-ship-the-scanner-core-as-one-go-binary.md)). Standard library only ([CON-013](../spec/wiki/constraints/CON-013-the-scanner-core-is-go-with-the-standard-library-only.md)). It finds sources and chooses toolchains ([FR-010](../spec/wiki/functional-requirements/FR-010-choose-the-toolchain-in-a-fixed-order.md)), runs the extractors and merges their fragments ([FR-072](../spec/wiki/functional-requirements/FR-072-scan-with-the-go-core.md)), resolves the architecture file for the viewer ([FR-073](../spec/wiki/functional-requirements/FR-073-resolve-views-and-the-architecture-file-in-the-go-core.md)), which every scan shows ([FR-157](../spec/wiki/functional-requirements/FR-157-show-the-architecture-on-every-scan.md), `scanrules.go`), runs `check` ([FR-074](../spec/wiki/functional-requirements/FR-074-run-check-in-the-go-core.md)) and answers `query` ([FR-045](../spec/wiki/functional-requirements/FR-045-query-dependents-dependencies-paths-and-cycles.md)). `internal/jsonv` = JSON on `encoding/json`, with ordered keys and strings escaped for the viewer's `<script>`; `model` = nodes, edges, provenance and the JSON writer; `discover` = modules and files, walked in the file system's order, `jvmroots.go` the `src/<set>/{java,kotlin}` folders ([FR-117](../spec/wiki/functional-requirements/FR-117-scan-java-and-kotlin-files-outside-every-source-root.md)), `plain.go` the plain source roots, which `packageclause.go` finds by the package clauses ([FR-118](../spec/wiki/functional-requirements/FR-118-name-a-plain-source-roots-module-after-its-project-folder.md)); `toolchain` = candidates, `--describe`, the extractor run and the merge; `arch` = the architecture file, selectors, group precedence, rules, the reports of `check`, the model check of `check --model`, the views embedded in the viewer, the text of `describe`, `Planned`, the rules applied to a dependency `query allowed` asks about, `MarkNew`, the new dependencies of a cycle for `check --before`, the SARIF report and `Touches`, whether a violation's source is in a file `check --changed` lists, and `gaps.go`, what a scan did not see ([FR-145](../spec/wiki/functional-requirements/FR-145-report-the-gaps-of-a-scan-in-check.md)), read from the model alone; `query` = the answers of `query`: selections, elements by level, the shortest path, the cycles and whether a dependency is allowed ([FR-081](../spec/wiki/functional-requirements/FR-081-ask-whether-a-dependency-is-allowed.md)), as text or JSON; `cli` = options, messages and output (invalid arguments exit 2, [FR-078](../spec/wiki/functional-requirements/FR-078-reject-misuse-of-the-command-line-with-exit-code-2.md)), `help.go` the help of each command ([FR-077](../spec/wiki/functional-requirements/FR-077-explain-each-command-in-its-help.md)), `check.go` the `check` command, `loadmodel.go` the model `check` and `query` read, `review.go` its SARIF report ([FR-049](../spec/wiki/functional-requirements/FR-049-report-violations-as-sarif.md)), the paths it names and `--changed` ([FR-050](../spec/wiki/functional-requirements/FR-050-check-only-the-files-a-change-touches.md)), `query.go` the `query` command, `init.go` the `init` command, which writes the draft of `arch.NewDraft` ([FR-085](../spec/wiki/functional-requirements/FR-085-propose-a-draft-architecture-file.md)), `describe.go` the `describe` command ([FR-082](../spec/wiki/functional-requirements/FR-082-describe-the-architecture-in-a-few-lines.md)), `mcp.go` and `mcptools.go` the MCP server `depviewer mcp` ([FR-047](../spec/wiki/functional-requirements/FR-047-serve-scan-query-and-check-over-mcp.md), [BB-015](../spec/wiki/building-blocks/BB-015-mcp-server.md)), whose tools run the binary's own command line in a child process; `bundle` = unpacks the embedded files into `<user cache>/depviewer/<hash>/` and runs the one-time `npm ci` and `dart pub get` there behind done markers. It finds the viewer through `--template` (one file) or the parts in `DEPVIEWER_HOME/viewer/`, the extractors through `DEPVIEWER_HOME` and the jvm extractor through `DEPVIEWER_JVM_EXTRACTOR` (a jar or a classes folder), else `DEPVIEWER_HOME/build/depviewer.jar`, and a release build falls back to its embedded files; it never looks in the current folder. Build: `scripts/build.sh` (a release build for this machine, `build/depviewer`), or `go build -o build/depviewer-go ./cmd/depviewer` for a plain build that needs `DEPVIEWER_HOME`. A release build ([FR-076](../spec/wiki/functional-requirements/FR-076-build-release-binaries-for-six-platforms.md)) has the tag `release`: `embed.go` at the root (`embed_nojvm.go` without the jar, with the tag `nojvm` that `scripts/build.sh` adds when it finds no JDK) then fills the `fs.FS` that `files.go` declares with the parts of `viewer/` (`*.html`, `*.js`), `build/depviewer.jar` and the extractors. `scripts/build-binaries.sh` builds the jar (through `scripts/build.sh --embed`, which fails without a JDK) and the six binaries; `.github/workflows/release.yml` publishes them for a tag `vX.Y.Z`, with `SHA256SUMS` and the Homebrew formula `scripts/formula.sh` writes into the tap `flbaue/homebrew-depviewer` (secret `HOMEBREW_TAP_TOKEN`).

## Conventions

- Go core: the latest Go release, named in `go.mod` (now 1.27.4), standard library only, unit tests with `testing` only.
  `gofmt`, `go vet` and golangci-lint clean, no function above complexity 10 and no `//nolint` for
  `gocyclo`. For odd input the core does what Go does. It does not copy JDK behaviour (Java's
  number format, error texts, regex or string quirks) of the former Java core
  ([FR-071](../spec/wiki/functional-requirements/FR-071-ship-the-scanner-core-as-one-go-binary.md)).

## Invariants

- The model below: parents always come before children, `analysis` holds no local paths, a scan
  never starts a build tool in the project, and the JSON stays compact.
- The core's JSON writer (`internal/jsonv`) escapes `<`, `>` and `&` so the data cannot close the
  viewer's `<script>` element. A `jsonv.RawID` it writes as it is, unescaped: keep that for the
  MCP server's request ids and never put one in the viewer.
- A new node kind raises `format`: viewers refuse a model with a kind they do not know (`checkFields` in
  `viewer/20-data.js`).
- Each line of text output and of the log goes through `jsonv.OneLine`, because a name can have a line
  break ([CC-004](../spec/wiki/crosscutting-concepts/CC-004-names-from-scanned-code-are-untrusted.md)). An extractor does the same
  for its lines on stderr. The step `names` of `check.sh` scans such names.
- `internal/edit` is the server of `depviewer edit` ([BB-018](../spec/wiki/building-blocks/BB-018-edit-server.md)). `ServeHTTP` checks the key, `Host` and
  `Origin` before it looks at the path: add a path only behind that check, and a row to `internal/edit/server_test.go`
  ([QR-015](../spec/wiki/quality-requirements/QR-015-edit-mode-answers-only-its-own-browser-tab.md)). It listens on `127.0.0.1` only, and no option changes that.
  The two starts are in `internal/cli/editstart.go` ([FR-150](../spec/wiki/functional-requirements/FR-150-open-a-project-in-edit-mode.md)).
  The draft is in `internal/cli/editdraft.go` ([FR-151](../spec/wiki/functional-requirements/FR-151-group-code-on-a-draft.md)): each state is a `checkRun` that never changes, and each step names the
  number of the state its page shows (`at`), so that an old tab cannot overwrite a newer draft.
  `internal/cli/edittry.go` checks one rule on that state for an open form ([FR-152](../spec/wiki/functional-requirements/FR-152-edit-rules-with-forms.md)) and never makes a new state.
  A state also has the architecture file as the user knew it then. `internal/cli/editsave.go` writes the file only when it is still
  that one ([FR-153](../spec/wiki/functional-requirements/FR-153-save-the-draft-to-the-architecture-file.md)). `internal/cli/editreview.go` has the two lists of changes ([FR-158](../spec/wiki/functional-requirements/FR-158-review-changes-to-the-architecture-one-by-one.md)): the file against the commit, and the
  file on disk against the one the draft knows. `arch.Review` tells how an entry stands beside the draft and turns one, with those it needs. It reads
  that from the draft, so an undo needs nothing more. Only *Keep change* and *Leave out* are remembered, by the key of the change: another change of the same entry is open again.
  Its numbers are about the file. Those of a save (`edittaking.go`) say what taking an entry does to the draft, so they follow each step.
  `depviewer changes` (`changes.go`, `changesreport.go`, `since.go`) makes the same list and numbers. Two rules hold in `arch.Compare` and its `Merge`: taking nothing gives the draft, and taking all without own changes gives the file.
  `internal/cli/editaccept.go` writes the baseline ([FR-154](../spec/wiki/functional-requirements/FR-154-accept-violations-in-edit-mode.md)) with the text of
  `newEntries` and `baselineText`, which `check --update-baseline` writes too. The numbers come first and carry an id. A write names that id, so it never
  writes what the user did not see. It is no step: all states get the new baseline.
  `internal/cli/editrescan.go` scans again ([FR-155](../spec/wiki/functional-requirements/FR-155-rescan-in-edit-mode.md)) beside the steps, without the lock. Its model counts only with the step `rescan/show`.
  Each answer to a page that shows another model (`scan` in the request) brings the model, so a page never mixes two.
  A new field that `Embed` adds to a view also goes into `resolvedFields`, or a save writes it.
- `schema/` holds the JSON Schemas of the architecture file and of the JSON reports of `check` and
  `query` ([FR-086](../spec/wiki/functional-requirements/FR-086-validate-the-architecture-file-with-a-json-schema.md)). Change them
  with the format: `internal/arch/schema_test.go` compares their values with the code, and the step
  `schema` of `check.sh` fails on a report field they lack.
- The persisted view keys and the view format ([viewer/AGENTS.md](../viewer/AGENTS.md#invariants)):
  `arch.Resolve` and the viewer's `decide()` must agree.

## Data model (scanner → viewer contract)

```jsonc
{
  "format": 1, "title": "…", "generated": "yyyy-MM-dd HH:mm", "errors": 0,
  "skipped": [ { "module": "name", "language": "dart", "reason": "no supported Dart SDK found (…)", "causes": […] } ],
  "analysis": [ { "language": "java|kotlin|typescript|dart|go", "modules": ["name"], "tool": "javac", "version": "21.0.5",
                  "source": "override|project|path|pinned", "exact": true, "errors": 3 /* left out at 0 */,
                  "causes": [ { "code": "java-library-missing", "module": "name", "message": "…", "fix": "…|null" } ] /* with errors */,
                  "declared": [ { "version": "2.2.21|null", "modules": ["name"], "message": "…", "fix": "…|null" } ] /* kotlin; message and fix only when another minor version read them */,
                  "extractor": { "name": "…", "version": "…" } } ],
  "edgeKinds": ["uses", "extends", "implements", "call", "new", "access"],
  "nodes": [ { "n": "name", "k": "kind", "p": parentIndex, "l": line, "loc": lines,
               "t": 1 /*test*/, "s": 1 /*static*/, "v": "+|#|-|~", "q": "qualified.name", "path": "src/…/X.java",
               "key": "T:module:qualified.name", "lang": "java" /*files*/, "eco": ["jvm"] /*externals*/ } ],
  "edges": [ [fromIndex, toIndex, kindIndex, count, [line, …]] ]
}
```

- Node kinds: `module`, `package` (one node per name segment; the viewer merges chains),
  `file`, `class|interface|enum|record|annotation|object|typealias|namespace|mixin|extension`,
  `ctor|method|field|enumconst` (top-level functions/variables of Kotlin, TypeScript, Dart and Go are
  direct children of their `file`); folder-based packages (TypeScript, Dart, Go) carry `"sep": "/"`,
  `ext-root`, `ext-package`, `ext-type`. Optional fields are omitted when empty/default.
- `format` ([FR-160](../spec/wiki/functional-requirements/FR-160-write-the-model-in-one-versioned-format.md)) is `model.Format`, and `FORMAT` in the viewer. Raise both when an earlier reader would
  misread the model, not when an optional field joins. A model without `format` is from an earlier
  version: `arch.Key`, `Graph.language` and the viewer's `buildKey()` and `langOf()` then work out its
  keys and languages from names. A higher `format` exits 2 (`arch.FormatProblem`), and the viewer refuses it.
- `skipped` lists each module that was not scanned, also when it is empty. The reason names no local
  path. A module that was scanned but lost every file, for example to build constraints, cgo, a syntax
  error or `analysis_options.yaml`, is not listed. The log has a note about it, and `check` finds it by
  comparing `analysis` with the files in the model. In a model without `format`, what was skipped is unknown.
- `causes` say why a module was skipped or a language has errors ([FR-148](../spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md)). An extractor names only the
  code. The texts are in one table, `internal/toolchain/causes.go`, and `docs/incomplete-results.md` explains each
  code (`TestEveryCauseIsDocumented`). A code that is in use keeps its meaning: agents read it.
- `declared` ([FR-164](../spec/wiki/functional-requirements/FR-164-report-when-kotlin-is-read-with-another-version.md)) has the Kotlin version each module declares, `null` when none can be read. `internal/toolchain/kotlindeclared.go` compares it
  with the one used and writes the texts. `internal/arch/versions.go` reads them for the reports. A Kotlin entry without it is from before FR-164.
- `key` is the persisted view key. The core builds it (`model.Key`). Everything else reads it, and in a
  model with a `format` a missing key is an error. Members have none.
- `lang` is the language the extractor scanned the file as, with the names of `analysis`. `eco` is a
  list of `jvm`, `npm`, `dart` and `go`: packages of two ecosystems with one name share a node.
- **Parents always come before children** in `nodes`; the viewer relies on it.
- Edges go from the innermost declaring element (member, or type for `extends`/annotations) to the
  most specific target that exists in the model (member → type → external top-level type).
  Imports, `this`/`super`, local variables and compiler-generated code produce no edges.
- `analysis` (provenance, [FR-011](../spec/wiki/functional-requirements/FR-011-record-the-provenance-of-every-language-and-module.md)) has one entry per language and set of
  modules, in scan order. Rule violations take `exact` from it. The entries' `errors`
  add up to the model's ([FR-119](../spec/wiki/functional-requirements/FR-119-count-errors-per-language-and-mark-incomplete-languages.md));
  an entry with no modules holds those of modules that did not load. It holds no local paths: models
  are shared. A scan uses the project's toolchain but never runs its build
  ([CON-015](../spec/wiki/constraints/CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build.md)).
- A module without a file to scan (none, all excluded, or only tests with `--no-tests`) goes to the extractor but is
  in neither `skipped` nor `analysis` (`hollow` in `internal/toolchain/toolchain.go`).
- `knownLimits` in `internal/arch/gaps.go` lists the kinds of dependency an extractor never records. The step
  `gaps` scans an example of each. Change the list, the step and `docs/languages.md` together.
- Keep the JSON compact; real projects have hundreds of thousands of edges.
