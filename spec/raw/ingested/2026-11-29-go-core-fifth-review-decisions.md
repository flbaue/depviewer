# Chat: decisions on the fifth review of the Go core capture

Continuation of SRC-040 on 2026-11-29, written down by the agent at the maintainer's request. A narrow fifth review in a fresh agent session checked the fixes of SRC-040. The agent put one fix for each finding to the maintainer, who answered "Apply all, then stop (Recommended)": no further review of this PR, further detail goes to each slice's implement plan.

1. Also embed `extractors/dart/describe_packages.json`, which Dart's `--describe` needs.
2. The root package has an untagged file declaring the `fs.FS`, empty in a plain build; the tagged `embed.go` fills it.
3. An interrupted unpack leaves no folder at the final path and is redone; leftover temporary folders are removed.
4. The temporary folder is a sibling in `<user cache>/depviewer/`. Losing a race to another scan counts as success. On Windows the rename is retried a few times.
5. The Windows and Linux jobs use the same pinned toolchains for the JSON comparison.
6. The Gatekeeper and SmartScreen steps go in the release notes and `docs/quick-start.md`; the README only points to the download (CON-012).
7. Slice 5 also updates `README.md`, `docs/quick-start.md` and `docs/languages.md` for the clone needing Go and the new JDK order.
8. The `java` on the `PATH` wins over `JAVA_HOME`, and a JDK reached both ways is tried once.
9. The missing-home error comes only when a scan needs a resource with no source; `--version`, `--help` and `check --model` always work.
10. `dart pub get` runs with the first Dart SDK that passes `--describe`; on failure the next SDK is tried in the same scan, as the Java core does.
11. FR-071 notes that a Go extractor with its own `go.mod` cannot be embedded; FR-053 settles how it ships.
