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
