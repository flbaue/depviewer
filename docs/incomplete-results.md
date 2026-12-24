# Incomplete results

A scan can miss code, for example because a toolchain is not installed. Then "no violations" proves
nothing about that code. [`depviewer check`](usage.md#checking-the-architecture) therefore lists the
gaps of its scan, and fails when code was skipped.

## The gaps in the report

The text report lists them before its last line:

```
gap  skipped  shop (dart): no supported Dart SDK found (install Dart 3.11 or later or set DEPVIEWER_DART)
gap  empty  example.com/tools (go): every file was left out, the messages of the scan say why
gap  errors  java: 5
gap  not recorded  go: side-effect imports
errors: 0, warnings: 0, baselined: 0, resolved: 0, overlaps: 0
```

| Gap | Meaning | `check` exits 2 |
|---|---|---|
| `skipped` | A module was not scanned, with the reason. | always, unless you pass `--allow-incomplete` |
| `empty` | A module was scanned, but no file of the language is in the model. The usual reason is normal: Go build constraints leave every file out. Files that do not parse are another. The messages of the scan say which it was. | never |
| `errors` | The errors that the language's tool reported, with their number. Some are expected, such as Java references to Kotlin code. The dependencies of the code with errors can be missing. | only with `--require-complete` |
| `not recorded` | A kind of dependency that depviewer never records for the language ([languages](languages.md)). | never |

A model that an earlier version of depviewer wrote does not say what was skipped. `check --model` then
reports `gap  skipped  unknown` and exits 2 too. Scan again to get a model that says it.

A folder you leave out with `--exclude` or the `"exclude"` list of the architecture file is no gap. Neither is a package or module without any file to scan, such as
one that has only tests when you pass `--no-tests`.

The JSON report has the gaps in the field `gaps`, with the lists `skipped`, `empty`, `errors` and
`limits` ([schema](schemas.md)). `skipped` is `null` when it is unknown. The SARIF report has them as
notifications of the run (`invocations[0].toolExecutionNotifications`), so they annotate no line of code.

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
