# Findings from scanning depviewer with itself

Date: 2026-12-10. depviewer v0.4.0 (Homebrew), on a `git archive` copy of `main` at e474c17.
Toolchains: JDK 17.0.9, Node with the pinned TypeScript 5.9.3, Dart 3.14.0, Go 1.27.4.

## What was run

1. A scan of the copy without `--trust-project`, then the same scan with it.
2. The same pair again after two fixes on the copy: `dart pub get` in `extractors/dart`, and the
   copy's folder renamed from `src` to `depviewer`.

| | Run 1 (before the fixes) | Run 2 (after the fixes) |
|---|---|---|
| Files | 14 Java, 1 TS, 2 Dart, 89 Go in 5 modules | same |
| Types, members | 102, 1973 | same |
| Distinct dependencies | 11348 | 11549 |
| External packages, external types | 58, 391 | 60, 483 |
| Errors in the model | 108 (all Dart) | 0 |
| Cycles at package level | none | none |
| Without vs. with `--trust-project` | identical except `"trusted": true` | identical except `"trusted": true` |

The scan takes about 30 seconds, including the first-time `npm ci` and `dart pub get` of the
extractors.

## Findings

### 1. No way to exclude folders from a scan

I checked this: `depviewer --no-tests .` on the repository root (with `build/` present) found
21 modules. Of them, 5 are depviewer's own and 16 are fixtures: `fixture`, `app`, `impl`,
`client`, `@acme/core`, `shop_core`, `example.com/shop`, `depviewer-ui-tests` and others.
`--no-tests` skips test source folders, not fixture projects under `test/` or `build/`. To work
around it, I scanned a `git archive` copy with `test/` removed. Ideas: honour `.gitignore`, add
an `--exclude <glob>` option, or both.

### 2. Java outside the Maven/Gradle layout is lost when other languages are present

The jvm extractor's 14 files sit in `extractors/jvm/src/depviewer/`, with no `src/main/java`.

- **The repository root scan leaves them out entirely.** All 6 Java modules it found are
  fixtures. Probable cause, not yet confirmed in the code: the fixtures have
  `src/main/{java,kotlin}` folders, and once such folders exist, the "plain Java/Kotlin source
  root" fallback no longer applies. In the copy, the root also has a `go.mod` and the files were
  found, so `go.mod` is not the cause. Nothing in the output says that Java files were skipped.
- **In the copy without `test/`, they are found, but they take the scan root's name.** There
  they form one module named after the folder that was scanned: `src` in run 1, `depviewer` in
  run 2, never `extractors/jvm` or `jvm`. So the module name depends on where the user scans
  from, and it collides with the project's own name.

Also unexplained so far: the repository root scan has fewer distinct dependencies (9408) than the
copy (11549), although it holds more modules.

### 3. A Dart package without `dart pub get` is half-analysed, but the model says `exact: true`

Without `.dart_tool/package_config.json`, the 2 Dart files gave 108 errors (unresolved imports).
After `dart pub get`, there were 0 errors, 201 more distinct dependencies, 92 more external types
and 2 more external packages. In run 1, the model's `analysis` entry for Dart still says
`"exact": true`. Only the `errors` count and the console note show that the result is
incomplete. Even with `--trust-project`, depviewer does not run `dart pub get` itself. It runs
`npm ci` and `dart pub get` for its own extractors, but not for the project.

### 4. The Dart hint is printed twice

The line "no .dart_tool/package_config.json … run `dart pub get`" appears during the scan, and
the closing note "108 Dart errors … run 'dart pub get'" repeats it. One clear message would do.

### 5. `--trust-project` changes nothing for this repository

This is expected. depviewer needs none of the things the flag allows: no project-local TypeScript
(the copy has no `node_modules`), no annotation processors, no cgo and no Go toolchain switches.
The scan output does not say why the flag made no difference. A user who tries the flag to "get
more" has no way to tell that nothing here needed it.

### 6. File-level cycles inside Go packages

`query cycles --level file` reports cycles between the files of one Go package, e.g.
`internal/arch/{arch,cycles,embed,graph,rules,validate}.go`. In Go, a package is the unit and
its files reference each other freely, so these cycles are likely noise for Go users.

## Output files

In the session scratchpad: `deps-{untrusted,trusted}.{html,json}` (run 1) and
`fixed-{untrusted,trusted}.{html,json}` (run 2).
