# External packages by ecosystem

Source: chat between the maintainer and Claude on 2026-12-22, about ISS-035.
Drafted by the agent at the maintainer's request. Each answer is an option the maintainer chose.

- A rule names an external package of one ecosystem with a suffix: `ext:os@go`. A plain `ext:os` keeps matching every
  ecosystem. Scoped npm names such as `@angular/core` still work, because only a known ecosystem at the end counts.
- The ecosystems are `jvm` (Java and Kotlin), `npm` (TypeScript and JavaScript, with Node's own modules), `go` and `dart`.
- When a project uses `os` from Go and from Node, the viewer shows two rows, `os (go)` and `os (npm)`. The ecosystem is
  shown only when the project uses the same name from more than one.
- Priority Could.
