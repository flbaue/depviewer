# The open gaps of m5

Source: chat between the maintainer and Claude Code on 2026-12-09, after PR #61 (m5 scan precision)
was opened and while its CI ran.

The maintainer asked: "what about the open gaps?"

The agent listed five gaps that the fresh-session reviews of m5 had found and the PR left for the
maintainer, each with a recommendation:

| Gap | What happens today | Recommendation |
|---|---|---|
| Saved Flutter views (FR-069) | Views saved with `R:app…` keys stop matching after the rename to `android (<app>)`. | A small migration in `loadViews()`: if a saved module is missing and the model has exactly one `android (…)` module, carry the keys over. Architecture files (`module:app`) need a hand edit either way, and the docs say so. |
| Several Gradle modules under `android/` (FR-069) | `android/app` and `android/lib` merge into one module, and same-path files can collapse. | Name only the module in `android/app` after the app and give others `android/<folder> (<app>)`. That needs a change to FR-069's text. |
| Java + Kotlin or Kotlin + Kotlin duplicates (FR-099) | Two such classes in different modules become one node. FR-099's text says both stay, but its criterion only tests Java. | Narrow FR-099 to Java now. Kotlin duplicates come with FR-052 (Kotlin compiler, m7). |
| Processor-generated files (FR-105) | With `--trust-project`, a type MapStruct or Dagger writes as a new file shows up as an external in the project's own package. | Leave uses of such a type out as generated, like Lombok members. One small requirement. |
| k+1 javac runs (FR-099) | A project where k modules share a class name scans about k+1 times as long. | Accept for now. Reading the declared module dependencies (FR-101, m9) could later limit each run to the modules it needs. |

The agent added that each goes through capture first, then implement.

The maintainer: "apply recommandations"

## The grilling, one question at a time

The agent grilled the recommendations against the wiki and asked one question at a time, each with a
recommended answer. The maintainer answered each with "yes, as recommended".

1. Module names under a Flutter app's `android/` (FR-069): the module in `android/app`, or in
   `android/` itself (a plugin), stays `android (<app>)`; every other module is named after its path
   below the app, for example `android/lib (<app>)`. The criteria get a second module `android/lib`
   that stays a module of its own.
2. Migrating saved views after the rename (FR-069): a migration in `loadViews()` as a new viewer
   requirement under FR-069, with a UI scenario, rather than the doc note only. When a saved key
   names a module the model lacks, and the model has exactly one `android (…)` module and no module
   `app`, the keys of `app` move to it. Architecture files and `--views` files, which the core reads,
   are not migrated.
3. FR-099 is narrowed to Java classes; a Kotlin class with the same name as a class in another
   module becomes one node with it until FR-052, which gets a criterion for it.
4. Types an annotation processor writes as new files: extend FR-105's text and criteria (a reference
   to such a type is left out and the type is not in the model) rather than a new requirement or a
   link to the declaration that triggered the processor.
5. The cost of the groups of FR-099: accepted, with a note in FR-099 and a criterion in FR-101 that,
   once the declared dependencies are read, each run compiles only its module and the modules it
   declares.
6. Release: FR-107 and the new criteria of FR-069 and FR-105 go into `m5-scan-precision`, built in a
   follow-up of PR #61.
7. FR-099's delivery: the maintainer confirmed that the new text only narrows it to what PR #61
   builds, so it keeps `delivery: implemented` with a new `delivery-checked`.
