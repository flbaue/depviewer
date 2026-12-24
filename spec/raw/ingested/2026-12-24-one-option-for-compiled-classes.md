# One option for compiled classes

Source: chat between the maintainer and Claude Code on 2026-12-24, during and after the review of PR #135 (FR-148). Drafted by the agent at the maintainer's request. Quotes are the maintainer's own words. The numbered answers are options the maintainer chose from the agent's questions.

## Background

FR-148 advises to build a project with Java next to Kotlin and to scan it with `--classes --cp` and the folders of the compiled classes. The agent tested what each option does alone, on a project with two modules and Kotlin 2.4.0:

| Options | Result |
|---|---|
| none | 10 errors, reported with `java-kotlin-references` |
| only `--classes` | the same 10 errors |
| only `--cp` with both folders | no error and no gap, but links to a Kotlin method with a parameter and to a constructor are missing |
| `--classes --cp` with both folders | no error, and these links are recorded |

The review of PR #135 also found that the MCP tools have `classpath`, but no option for `--classes`.

## The maintainer's words

- On the missing option of the MCP tools: "So what do we do about the mcp issue?" and, to the proposal of a requirement of its own: "yes, capture it after I merge #135"
- On the two options: "Maybe we should also prevent that people only give one of them? Or at least warn about it?"

The agent advised against preventing it, because each option is useful alone: `--cp` for library jars, `--classes` for projects without Java next to Kotlin.

## Answers to the agent's questions

1. What should be captured? → All three: `--classes` alone is enough, a warning when the project's own classes are on `--cp` without `--classes`, and a `classes` option for the MCP tools.
2. Which release? → v0.7.0.
3. What does `javac` get for a source file that changed after the build? → Classes older than their source are left out. The scan then reports `java-kotlin-references` and advises to build again.
4. How does depviewer say that `--classes` is missing? → With a note in the terminal and a known limit in the reports. It never fails a check.
5. Where in m13? → Next, before FR-150.
6. When does the note appear? → Only when the project's own classes on the classpath come from Kotlin files.
7. Do the same rules hold for class folders that come through `--cp` or `target/classpath.txt`? → Yes. With `--classes`, old classes are left out there too. Without it, the note appears.
8. What about a compiled class whose source file was deleted or renamed? → With `--classes` it is left out too.
9. Do annotation processors run from a class folder that `--classes` adds? → No. A folder named with `--cp` or in `target/classpath.txt` works as today.
10. Does answer 8 also hold for generated code, whose source lies in a folder that is not scanned? → No. A class is left out only when no source file for it exists in the project, also not in generated folders or excluded code.

The agent asked 8 to 10 after an independent review of its draft.

## Later decision

A comment on PR #138 from the maintainer's account, written with Claude Code, replaces most of the answers above: "Decision of 2026-12-24: FR-163 shrinks to the `classes` option for the MCP tools." The reason is the trial for FR-052 (analyse Kotlin with the Kotlin compiler), in which `javac` got the types of the Kotlin code without a build. FR-052 comes next in m13, after FR-148, and would soon replace most of FR-163.

- What stays: the `classes` option of the MCP tools, with the same meaning as `--classes` on the command line.
- What goes: `--classes` alone gives `javac` the compiled Kotlin classes, the rules for old classes, and the note and known limit about the project's own Kotlin classes on `--cp`.
- Until FR-052 is delivered, Java next to Kotlin still needs `--classes` together with `--cp`.

The agent then asked in the chat which of the two is built first. → FR-163, before FR-052. This replaces the place of FR-052 directly after FR-148.
