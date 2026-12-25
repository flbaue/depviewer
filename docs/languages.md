# Supported languages

One scan can cover a mixed repository. Each language is analysed as exactly as its available
tooling allows; the [requirements wiki](../spec/) has the details and known limitations.

| Language | How it is analysed | Exactness | Needs |
|---|---|---|---|
| Java | JDK compiler (`javac` Trees API): parses and attributes | Exact: overloads, inherited members, static imports… | JDK 17+ |
| Kotlin (`.kt`) | Kotlin compiler (K2) | Exact: overloads, inferred types, operators, extensions… | JDK 17+ and a Kotlin compiler 2.2 to 2.5 ([which one](#kotlin)) |
| TypeScript / JavaScript | TypeScript compiler API and type checker | Exact: imports, re-exports, default exports | Node.js 18+ |
| Dart (incl. Flutter) | Official Dart analyzer | Exact | Dart SDK 3.11+ |
| Go | `go/packages` and `go/types` | Exact | Go 1.26+ |

## Java

Parsed and attributed by the JDK's own compiler, so references resolve the way `javac` sees them.
Java and Kotlin are read together by the jvm extractor, a Java process that depviewer starts. Its JDK
is `DEPVIEWER_JAVA` (a `java` executable) if set, else the `java` on the `PATH`, else
`$JAVA_HOME/bin/java`. It needs 17 or later. A JDK that cannot run the extractor is reported with its
reason and the next one is tried. If the extractor fails, the scan and `check` stop with an error
instead of writing a model without Java and Kotlin. `DEPVIEWER_JAVA_OPTS` passes options such as
`-Xmx4g` to it.
Library types resolve when their jars are on the classpath; see [usage](usage.md#libraries-and-the-classpath-java-kotlin).

All Java modules of a scan are compiled together, so a reference into another module links to its
real declaration, whether or not the module's build file declares that module as a dependency. A
class with the same qualified name in two modules stays in the model twice, each copy in its module
with its own dependencies. A reference links to the copy in its own module. A reference from a module
without a copy is left out, because depviewer cannot tell which copy it means: it does not read the
dependencies a build file declares. Such a project is compiled once per module with a copy and once
for the other modules, each time with all files, one run after the other: the scan takes about that
many times as long, while it needs no more memory than one run. Errors a module without a copy would
only get from another module's copy are not counted
([spec](../spec/wiki/functional-requirements/FR-099-keep-classes-with-the-same-name-in-different-modules.md)).
The same goes for Kotlin classes, and for a Java class and a Kotlin class with one name. In Kotlin, a module
can lose a call when it has a class with the name of one in a module it uses, and the errors the compiler
reports for such classes are counted.

The Kotlin compiler gives `javac` the declarations of the project's Kotlin code, so Java references to it are
as exact as those to Java, without a build. They are missing only when the Kotlin code is
[not scanned](#kotlin).

In Java, a `permits` clause counts as a use of each type it names, so a sealed type and its subtypes in
other files form a cycle at type and file level. A type argument of a base type, such as `Payload` in
`extends Box<Payload>`, is a use, not a base type.

## Java and Kotlin files outside `src/<set>/{java,kotlin}`

They are scanned too, except the ones in `src/<name>/resources` of a project that has a
`src/<set>/{java,kotlin}` folder. depviewer finds their source roots by the package clauses:

1. A file whose folder ends in its package path gives the folder above that path:
   `tools/gen/src/g/Gen.java` with `package g` gives `tools/gen/src`.
2. Any other file, also one in the default package, joins the nearest root above it.
3. A file with no root above it makes its folder a root.

No root lies above the scanned folder; of two scanned folders one of which holds the other, the wider
one counts. The module is named after the root's folder, or after the
folder above it when the root is called `src`: here `gen`. Roots with one name are one module. When
two of their files have the same path, the scan keeps the first by sorted path and prints a note. A
note also names each such root in a tree that has `src/<set>/{java,kotlin}` folders. To leave files
out, use `--exclude`.

For such a module, jars, `target/classpath.txt` and compiled classes are also looked for in the folder
above its `src` and in the scanned folder. `--classes` leaves a class out when it cannot tell its source:
in a project with `src/<set>/{java,kotlin}` folders, or when it fits several files equally well,
also one left out for another with the same path.

Up to v0.4 such files were scanned only in a tree without any `src/{main,test}/{java,kotlin}`
folder, as one module named after the scanned folder. If your saved view, architecture file or
baseline names that module, change it by hand: the module in the keys `R:<module>`,
`P:<module>:<package>` and `F:<module>:<path>` (the path is now relative to the new root) and in
`module:<name>` selectors. Write the baseline again with `--update-baseline`.

Every `src/<set>/{java,kotlin}` folder of a project belongs to one module. When several source sets
declare the same class, such as Android's `debug` and `release` or the `expect` and `actual` classes of
Kotlin Multiplatform, each copy is in the model, in its own file, with its own members and
dependencies. The same goes for top-level functions, properties and type aliases in Kotlin. A
reference links to the copy in its own source set. In a set without a copy, such as `main` next to
`debug` and `release`, it is left out as ambiguous, as no build file is read to choose one.

The copies share one name in selectors, saved views and baselines: accepting a violation of the class
in `debug` also accepts the same one in `release`. With `--classes`, a compiled class goes to the source file
it names. If several sets have a file of that name with the class, it goes to the one in `main` or
`test`, as its output folder says, and is left out if that set has none. A module whose
source sets declare the same Java class is compiled once more for each set with a copy.

## Kotlin

Kotlin is read by the Kotlin compiler, which depviewer runs in its own process with a plugin that records what
each reference resolves to. Java and Kotlin references are included in both directions. depviewer takes the
first compiler it supports, 2.2 to 2.5:

1. `DEPVIEWER_KOTLIN`, a `kotlinc` folder or its `bin/kotlinc`.
2. The version that the build files of the project declare, from the cache of Gradle or Maven. It is there
   once you have built the project. For each module the declaration nearest to its folder counts, and in one folder the
   build file or `pom.xml` comes before the settings, the version catalog and `buildSrc`. In Maven a version in `pluginManagement` counts only when no plugin in use names one. Of these versions the newest supported one reads all modules.
   Maven's repository is the one that `localRepository` in `~/.m2/settings.xml` names, or
   `-Dmaven.repo.local=…` in the variable `MAVEN_ARGS` or `MAVEN_OPTS`, else `~/.m2/repository`.
3. The `kotlinc` on the `PATH`.

The third choice depends on the machine: the same code can give other results with another `kotlinc`. For
stable baselines set `DEPVIEWER_KOTLIN`, or keep the build's cache. The reports name the modules that were
read with [another version than they declare](incomplete-results.md#kotlin-read-with-another-version).

depviewer downloads no compiler. A scan prints which one it uses, and names each one it cannot use or find. If there is
none, the Kotlin code is skipped, the reports name the module under `toolchain-missing`, and
[`check` exits with 2](incomplete-results.md). Java code is still scanned. A project with Kotlin 2.1 or older
needs a newer `kotlinc` on the `PATH`, which reads its code with the rules of the newer version.

The compiler needs the libraries like `javac` does; see [usage](usage.md#libraries-and-the-classpath-java-kotlin).
What it cannot resolve is counted as an error, and the scan goes on. Errors that depend only on settings of
the build are not counted: missing opt-ins, experimental features, explicit API mode, the JVM target,
deprecations raised to an error, and an `expect` without its `actual`.

- An `operator` or `infix` call such as `a + b`, a destructuring and a delegate count as a call of the
  function that declares them.
- An extension belongs to the file that declares it and is named after its receiver, such as
  `List<Item>.total`.
- Compiler plugins do not run, so what they generate, such as `serializer()` of kotlinx.serialization, is
  unresolved.
- `.kts` files are not scanned.
- A file that cannot be read, nests code deeper than 200 levels or declares a class with more than 200
  supertypes in a chain is left out, named and counted as an error. A file that is not valid UTF-8 is scanned,
  named and counted too.
- A Java class that `--exclude` leaves out is unresolved in Kotlin code too.
- A module that names a Java class with copies in several modules is compiled once more for each module or
  source set with a copy, which takes longer.
- A chain of more than a hundred `else if` branches that call generic functions can take the compiler many
  seconds.

Details: [spec](../spec/wiki/functional-requirements/FR-052-analyse-kotlin-with-the-kotlin-compiler.md).

## TypeScript / JavaScript

Files `.ts .tsx .mts .cts .js .jsx .mjs .cjs` below each `package.json`, analysed with the
TypeScript compiler API, respecting each module's `tsconfig.json`. All modules that use the same
TypeScript are analysed in one run (also when pnpm links it into every package), so in a monorepo an import of a sibling workspace package (linked into
`node_modules` by npm, yarn or pnpm) links to its declarations
([spec](../spec/wiki/functional-requirements/FR-012-link-the-modules-of-a-monorepo.md)). A package
whose types point to built `.d.ts` files instead of its sources still shows up as an external, and
so do references between packages that use different TypeScript versions. Node is found as `node` on the
`PATH`, or set `DEPVIEWER_NODE`. Details: [spec](../spec/wiki/functional-requirements/FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler.md).

The `typescript` package is chosen per module, in this order
([spec](../spec/wiki/functional-requirements/FR-010-choose-the-toolchain-in-a-fixed-order.md)):

1. `DEPVIEWER_TYPESCRIPT`, the folder of a `typescript` package;
2. the project's own, in `node_modules/typescript` of the module or a parent folder. Loading
   it runs code from the project folder ([usage](usage.md#what-a-scan-runs));
3. the package of the `tsc` on the `PATH`;
4. a pinned copy that `npm ci` installs into `extractors/typescript/` on first use (for the
   [release binary](usage.md#the-release-binary), into its cache folder).

A re-export (`export * from`) or a side-effect import (`import "./a"`) gives no dependency, which `check`
names as a [known limit](incomplete-results.md). A use through a re-export links to the declaration.

`Service["run"]()` and a constant destructured from an object count like `Service.run()`. A dynamic key
is not guessed. An unresolved name counts as an error, also in JavaScript that the compiler does not
check: a name nobody declares is one error there. That includes names of the runtime such as `process`
when `@types/node` is missing. An import of a missing module in such a file is not counted.

Only TypeScript 5 and 6 are used (7 has no JavaScript compiler API). An unsupported version is
reported and the next one is tried. The scan prints which one it chose, for example
`TypeScript/JavaScript: typescript 5.9.3 (project: …/node_modules/typescript) for shop-web`. Two
machines can therefore choose different versions; set `DEPVIEWER_TYPESCRIPT` in CI to pin one.

## Dart

Analysed with the official Dart analyzer; all packages of a scan that use the same Dart SDK are
analysed together, so references between them link to the real declarations. The Dart SDK is chosen in this order:
`DEPVIEWER_DART`, the project's Flutter SDK (FVM's `.fvm/flutter_sdk`, or `flutterRoot` in
`.dart_tool/package_config.json`), then `dart` on the `PATH` (Flutter's
bundled `dart` works). There
is no pinned SDK. Dart 3.11 or later before 4 is used, as the pinned analyzer needs; another version is reported and the next one
is tried. The extractor's dependencies are installed with
`dart pub get` on first use. Run `dart pub get` / `flutter pub get` in your project first so imports
of other packages resolve. Details: [spec](../spec/wiki/functional-requirements/FR-006-analyse-dart-with-the-dart-analyzer.md).
An overloaded operator is a call to its declaration, so `a[i] += 1` calls `[]` and `[]=`. Operators of
`dart:core` and comparisons with `null` give no dependency. Neither does an `export`, which `check` names as
a [known limit](incomplete-results.md).

In a Flutter app, the Java and Kotlin code in `android/app` (or in `android/` itself, for a plugin)
is the module `android (<app>)`, where `<app>` is the `name` in the app's `pubspec.yaml`. Any other
Gradle module below `android/` is named after its folder, such as `android/lib (<app>)`. Before,
the module of `android/app` was named `app`. The viewer moves the assignments of views saved for
`app` to `android (<app>)` when it loads them ([viewer](viewer.md#views-and-groups)); an
architecture file that names `module:app` must be changed by hand. `GeneratedPluginRegistrant.java`, which Flutter's
tool writes, is not scanned, so its references to the Android and Flutter jars add no compile errors.
References between Dart and the native code are not guessed. The Swift and Objective-C code in `ios/`
is not scanned: depviewer has no extractor for those languages
([spec](../spec/wiki/functional-requirements/FR-069-give-native-platform-modules-of-flutter-apps-useful-names.md)).

## Go

Analysed by a Go extractor on `golang.org/x/tools/go/packages` and `go/types` (vendored, compiled
once per Go version into the user cache), so references resolve exactly. The `go` is `DEPVIEWER_GO`
if set, else the `go` on the `PATH`; Go 1.26 or later is used, with no upper bound, and without a
supported `go` the language is skipped with a note. Each folder with a `go.mod` is one module, named
by its module path. The modules a `go.work` lists are loaded together in workspace mode, so an
import between them links to the real declaration; every other module is loaded alone with its own
`vendor/`. A module that needs a newer Go switches to it as your `GOTOOLCHAIN` allows, and the
provenance names the Go version that loaded it. When no switch is allowed, or that Go
cannot be downloaded, the module is skipped with a note and counts as one error. When a `go.work` does not load, for instance because it
lists such a module, its other modules are loaded alone, with a note. Go downloads missing
modules as your `GOPROXY` says. The scan never changes `go.mod`, `go.sum` or `go.work.sum`: it passes
`-mod=vendor` or `-mod=readonly`, whatever your `GOFLAGS` say, and loads a `go.work` from a temporary copy. The
platform is `linux/amd64` unless you set `GOOS`/`GOARCH` (also with `go env -w`), so files for other platforms stay out on every machine.
Build tags in your `GOFLAGS`, also those set with `go env -w`, apply. Cgo
files load with the C compiler (on a `linux/amd64` host, or with `GOOS` and `GOARCH` set). Packages follow folders; a type is
`<import path>.<Name>`, and a method declared in another file than its type is a top-level `T.M()`
of its own file. Cycles at type level count it for its type. A dependency needs a use of a name: an import
alone gives none, so a side-effect import such as `import _ "github.com/lib/pq"` is not in the model.
`check` names this as a [known limit](incomplete-results.md). All `init` functions of a file are one source, so a baseline that accepts a
violation of one accepts the same dependency of another. An import that resolves to no module becomes an external named by its import path, with a hint to
run `go mod download`. Details: [spec](../spec/wiki/functional-requirements/FR-053-analyse-go.md).

## How the languages fit together

All languages produce the same model (module › package › file › type › member, plus dependencies),
so the viewer, views and groups work the same for every language. Each external language is read by
an extractor that speaks one versioned contract ([spec](../spec/wiki/crosscutting-concepts/CC-002-extractor-contract.md)).
To see what an extractor received and printed, set `DEPVIEWER_FRAGMENTS` to a folder: every run's
request and raw fragment are kept there.
Architecture: [spec](../spec/wiki/decisions/DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract.md).
