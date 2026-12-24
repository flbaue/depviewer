# Incomplete results

A scan can miss code, for example because a toolchain is not installed. Then "no violations" proves
nothing about that code. [`depviewer check`](usage.md#checking-the-architecture) therefore lists the
gaps of its scan, and fails when code was skipped.

## The gaps in the report

The text report lists them before its last line:

```
gap  skipped  shop (dart): no supported Dart SDK found (install Dart 3.11 or later or set DEPVIEWER_DART) (toolchain-missing)
gap  empty  example.com/tools (go): every file was left out, the messages of the scan say why
gap  errors  java: 5 (java-kotlin-references, java-library-missing)
gap  not recorded  go: side-effect imports
errors: 0, warnings: 0, baselined: 0, resolved: 0, overlaps: 0
```

| Gap | Meaning | `check` exits 2 |
|---|---|---|
| `skipped` | A module was not scanned, with the reason. | always, unless you pass `--allow-incomplete` |
| `empty` | A module was scanned, but no file of the language is in the model. The usual reason is normal: Go build constraints leave every file out. Files that do not parse are another. The messages of the scan say which it was. | never |
| `errors` | The errors that the language's tool reported, with their number. Java references to Kotlin code give some until you [scan a build](#how-to-complete-a-scan). The codes in parentheses are the [causes](#how-to-complete-a-scan). The dependencies of the code with errors can be missing. | only with `--require-complete` |
| `not recorded` | A kind of dependency that depviewer never records for the language ([languages](languages.md)). | never |

A model that an earlier version of depviewer wrote does not say what was skipped. `check --model` then
reports `gap  skipped  unknown` and exits 2 too. Scan again to get a model that says it.

A folder you leave out with `--exclude` or the `"exclude"` list of the architecture file is no gap. Neither is a package or module without any file to scan, such as
one that has only tests when you pass `--no-tests`.

The JSON report has the gaps in the field `gaps`, with the lists `skipped`, `empty`, `errors` and
`limits` ([schema](schemas.md)). `skipped` is `null` when it is unknown. The JSON answers of `query` and the
tools of the MCP server have the same field. The SARIF report has them as
notifications of the run (`invocations[0].toolExecutionNotifications`), so they annotate no line of code.

## How to complete a scan

Each skipped module and each language with errors has its causes: a stable code, the module, what
happened and what to try. The scan prints them as notes, the JSON reports have them in `causes` with the
fields `code`, `module`, `message` and `fix`, and the viewer shows them in the tooltip of a language
marked *incomplete*. depviewer never runs a suggested command itself.

| Code | What happened | What to try |
|---|---|---|
| `java-library-missing` | A Java file uses a library that is not on the classpath. | Let the build write `target/classpath.txt`, or pass the jars with `--cp` ([classpath](usage.md#libraries-and-the-classpath-java-kotlin)). |
| `java-kotlin-references` | Java code refers to the project's Kotlin code, which `javac` does not see. | Build the project, then scan it with `--classes --cp` and the folders of the compiled classes, such as `depviewer --classes --cp target/classes .`. Name the folder of every module: `--cp a/target/classes:b/target/classes`, with `;` instead of `:` on Windows. The folder is `build/classes/kotlin/main` with Gradle. Build again after each change: `javac` sees the Kotlin code as it was at the last build, and a scan with old classes looks complete. Without a build, depviewer matches these references by name. Some calls and accesses in expressions that use Kotlin code or its types are then not recorded, such as `run()` in `kotlinThing.make().run()` or in `javaThing.take(kotlinThing).run()`. The report then names them as a known limit. |
| `processor-crashed` | An annotation processor of the project threw an exception. The code is scanned without the generated code, so dependencies on generated members can be missing. | Check that the project builds with the same JDK. |
| `go-module-missing` | A Go module is not downloaded. | Run `go mod download` in the module. Run `go get` for a package that no module in `go.mod` provides. |
| `go-too-old` | The Go module needs a newer Go than the one that loads it, or that Go could not be started. The module is not scanned. | Install the version that `go.mod` names, or let `GOTOOLCHAIN` switch to it. |
| `dart-packages-missing` | A Dart package has no `.dart_tool/package_config.json`. | Run `dart pub get` or `flutter pub get` in the package. |
| `npm-packages-missing` | TypeScript code imports a package that no `node_modules` folder has. It is `@types/node` for the names and modules of Node.js. It is also the types of a test runner or jQuery for names such as `describe` and `$`, also in plain JavaScript. A package that plain JavaScript imports is no error when it is missing, so the scan does not report it and its dependencies are missing without a note. | Run `npm install`, or the install command of the project's package manager. Add a package that `package.json` does not list. |
| `toolchain-missing` | No supported toolchain of the language was found. The module is not scanned. | Install one, or name it with the variable `DEPVIEWER_JAVA`, `DEPVIEWER_GO`, `DEPVIEWER_DART`, `DEPVIEWER_NODE` or `DEPVIEWER_TYPESCRIPT`. |
| `extractor-not-prepared` | depviewer could not install or start its own extractor, for example without network on the first scan. The module is not scanned. | Allow the one-time download, or delete depviewer's cache folder so that the next scan writes it again. |
| `extractor-failed` | depviewer's extractor broke off or printed a broken result. The module is not scanned. | Report it to depviewer with the messages of the scan. |
| `other-errors` | The language's tool reported errors of another kind, such as a mistake in the code, or a Kotlin file could not be read in full. The messages of the scan name the file. | Build the project and fix the first error it shows. |

When a library or package is missing, the file's other errors count towards that cause. An error counts as
`java-kotlin-references` only when what it names is Kotlin code. Some valid Java code next to Kotlin still shows as
`other-errors`, for example code that throws a Kotlin exception, overrides `toString` in a subclass of a Kotlin class, or
passes such an object or a lambda to a Java method. Such a call is not recorded either. The scan of a built project with
`--classes --cp` has none of these errors. If it reports the library `kotlin.jvm.functions`, add the jar of the Kotlin
standard library to `--cp`.

A model that an earlier version wrote names no causes.

## Exit code 2 with a report

`check` writes the full report first, also with violations or `--fail-on never`. An incomplete scan and
invalid input both exit 2. After an incomplete scan there is a report on stdout, after invalid input
there is none.

- `--allow-incomplete` accepts skipped code. The exit code is then the one of the violations, and the
  report still lists the gaps. Use it where a toolchain is missing on purpose.
- `--require-complete` also exits 2 when the scan has errors.
- Both together are invalid.

`--update-baseline` leaves the baseline as it is when the check would exit 2 for its gaps, because it
would drop the entries of the code it did not see. With `--allow-incomplete` it writes the file.

When no checked view has rules or patterns, `check` reads no code. It then exits 0 and lists no gaps.
