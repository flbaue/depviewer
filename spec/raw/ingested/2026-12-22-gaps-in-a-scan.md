# Gaps in a scan

Source: chat between the maintainer and Claude on 2026-12-22, about ISS-033.
Drafted by the agent at the maintainer's request. Each answer is an option the maintainer chose.

- `check` reports the gaps of its scan: skipped modules and languages, languages with errors, and the kinds of
  dependency an extractor never records, such as Go side-effect imports.
- The exit code stays as it is. A new option makes `check` fail when an input was skipped or had errors. Known limits
  never fail it.
- The option is called `--require-complete`. "Complete" also says that no input was skipped.
- The gaps appear in the text, JSON and SARIF reports of `check`. The viewer stays as it is.
- Priority Should.
