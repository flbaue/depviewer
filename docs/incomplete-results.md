# Incomplete results

A scan can miss code, for example because a toolchain is not installed. Then "no violations" proves
nothing about that code. [`depviewer check`](usage.md#checking-the-architecture) therefore lists the
gaps of its scan, and fails when code was skipped.

## The gaps in the report

The text report lists them before its last line:

```
gap  skipped  shop (dart): no supported Dart SDK found (install Dart 3.11 or later or set DEPVIEWER_DART) (toolchain-missing)
gap  empty  example.com/tools (go): every file was left out, the messages of the scan say why
gap  errors  java: 5 (java-library-missing)
gap  not recorded  go: side-effect imports
gap  version  legacy (kotlin): The project declares Kotlin 2.2.21, but its code was read with Kotlin 2.4.0 from the PATH. Build the project once, …
errors: 0, warnings: 0, baselined: 0, resolved: 0, overlaps: 0
```

| Gap | Meaning | `check` exits 2 |
|---|---|---|
| `skipped` | A module was not scanned, with the reason. | always, unless you pass `--allow-incomplete` |
| `empty` | A module was scanned, but no file of the language is in the model. The usual reason is normal: Go build constraints leave every file out. Files that do not parse are another. The messages of the scan say which it was. | never |
| `errors` | The errors that the language's tool reported, with their number. The codes in parentheses are the [causes](#how-to-complete-a-scan). The dependencies of the code with errors can be missing. | only with `--require-complete` |
| `not recorded` | A kind of dependency that depviewer never records for the language ([languages](languages.md)). | never |
| `version` | Kotlin code that was read with [another version](#kotlin-read-with-another-version) than its modules declare. No code is missing. | never |

A model that an earlier version of depviewer wrote does not say what was skipped. `check --model` then
reports `gap  skipped  unknown` and exits 2 too. Scan again to get a model that says it.

A folder you leave out with `--exclude` or the `"exclude"` list of the architecture file is no gap. Neither is a package or module without any file to scan, such as
one that has only tests when you pass `--no-tests`.

The JSON report has the gaps in the field `gaps`, with the lists `skipped`, `empty`, `errors`,
`limits` and `versions` ([schema](schemas.md)). `skipped` and `versions` are `null` when they are unknown. The JSON answers of `query` and the
tools of the MCP server have the same field. The SARIF report has them as
notifications of the run (`invocations[0].toolExecutionNotifications`), so they annotate no line of code.

## How to complete a scan

Each skipped module and each language with errors has its causes: a stable code, the module, what
happened and what to try. The scan prints them as notes, the JSON reports have them in `causes` with the
fields `code`, `module`, `message` and `fix`. The viewer shows them in the tooltip of a language marked
*incomplete*. Its header also says *Scan incomplete* with the number of causes. That line leads to the list in
the overview, which names each cause once, also those of skipped modules. Without a Kotlin compiler, the
skipped Kotlin code and the Java errors that follow from it are one cause there. depviewer never runs a
suggested command itself.

| Code | What happened | What to try |
|---|---|---|
| `java-library-missing` | A Java file uses a library that is not on the classpath. | Let the build write `target/classpath.txt`, or pass the jars with `--cp` ([classpath](usage.md#libraries-and-the-classpath-java-kotlin)). |
| `kotlin-library-missing` | A Kotlin file uses a library that is not on the classpath. | The same as for `java-library-missing`. |
| `processor-crashed` | An annotation processor of the project threw an exception. The code is scanned without the generated code, so dependencies on generated members can be missing. | Check that the project builds with the same JDK. |
| `go-module-missing` | A Go module is not downloaded. | Run `go mod download` in the module. Run `go get` for a package that no module in `go.mod` provides. |
| `go-too-old` | The Go module needs a newer Go than the one that loads it, or that Go could not be started. The module is not scanned. | Install the version that `go.mod` names, or let `GOTOOLCHAIN` switch to it. |
| `dart-packages-missing` | A Dart package has no `.dart_tool/package_config.json`. | Run `dart pub get` or `flutter pub get` in the package. |
| `npm-packages-missing` | TypeScript code imports a package that no `node_modules` folder has. It is `@types/node` for the names and modules of Node.js. It is also the types of a test runner or jQuery for names such as `describe` and `$`, also in plain JavaScript. A package that plain JavaScript imports is no error when it is missing, so the scan does not report it and its dependencies are missing without a note. | Run `npm install`, or the install command of the project's package manager. Add a package that `package.json` does not list. |
| `toolchain-missing` | No supported toolchain of the language was found. The module is not scanned. For Kotlin, only the module's Kotlin code is left out and Java is still scanned. Its errors that come from the missing Kotlin code have this cause too. | Install one, or name it with the variable `DEPVIEWER_JAVA`, `DEPVIEWER_GO`, `DEPVIEWER_DART`, `DEPVIEWER_NODE` or `DEPVIEWER_TYPESCRIPT`. For Kotlin, build the project once and scan again: its compiler is then in the cache of Gradle or Maven. For a project on a version that depviewer does not support, put a supported `kotlinc` on the `PATH` or name it with `DEPVIEWER_KOTLIN` ([Kotlin](languages.md)). |
| `extractor-not-prepared` | depviewer could not install or start its own extractor, for example without network on the first scan. The module is not scanned. | Allow the one-time download, or delete depviewer's cache folder so that the next scan writes it again. |
| `extractor-failed` | depviewer's extractor broke off or printed a broken result. The module is not scanned. If the Kotlin compiler ran out of memory, the report says so, and only the module's Kotlin code is left out. | Report it to depviewer with the messages of the scan. For too little memory, set `DEPVIEWER_JAVA_OPTS=-Xmx4g` or more for the scan. |
| `other-errors` | The language's tool reported errors of another kind, such as a mistake in the code, or a Java or Kotlin file could not be read in full. The messages of the scan name the file. | Build the project and fix the first error it shows. |

When a library or package is missing, the file's other errors count towards that cause.

A model that an earlier version wrote names no causes.

## Kotlin read with another version

One Kotlin compiler reads all modules of a scan ([which one](languages.md#kotlin)). It can resolve the same code to
other declarations than the project's own version does. The scan, the reports and the tooltip of Kotlin in the viewer
therefore name each module whose declared version differs from the one used, such as 2.2 and 2.4. A difference only in
the patch version, such as 2.2.0 and 2.2.21, is not reported. The exit code never changes because of it.

| Case | What to try |
|---|---|
| depviewer does not support the declared version. The entry names the supported range. | Nothing. |
| depviewer can read no declared version, for example because a convention plugin or a parent POM outside the project sets it. | Set `DEPVIEWER_KOTLIN` to a compiler of the project's version. If it is set already, there is nothing to do: depviewer cannot compare the versions. |
| Another module declares a newer supported version. | Nothing, because one compiler reads all modules. |
| `DEPVIEWER_KOTLIN` chose another version. | Unset it, or set it to a compiler of the declared version. |
| The declared compiler is not in the cache of Gradle or Maven. | Build the project once and scan again. |

In the JSON reports each entry of `gaps.versions` has the fields `language`, `declared` (`null` when it is unknown), `used`, `source`
(`override`, `project` or `path`), `modules`, `message` and `fix`. The list is `null` for a model of v0.6 or earlier.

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
