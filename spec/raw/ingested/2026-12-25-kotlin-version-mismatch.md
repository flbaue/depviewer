# Report when Kotlin is read with another version

Source: chat between the maintainer and Claude Code on 2026-12-25, after the delivery of FR-052. Drafted by the agent. The answers are options the maintainer chose from the agent's questions.

## Background

depviewer reads Kotlin with a compiler it finds: the one from `DEPVIEWER_KOTLIN`, the version the project declares, or the `kotlinc` on the `PATH`. Another version than the declared one can give other links, and which one runs can depend on the machine. The scan prints the version it used, but the reports do not compare it with the declared one.

The agent suggested to report the difference as a follow-up of FR-052. The maintainer agreed, with this order: first the automatic comparison with `kotlinc` (PR #147), then this requirement, then FR-150.

## Answers to the agent's questions

1. When should the report say so? → When the minor version differs. 2.2 against 2.4 is reported, 2.2.0 against 2.2.21 is not.
2. What should it do in `check`? → Only list it. The text, JSON and SARIF reports name both versions and how to get the declared one, like a known limit. The exit code never changes, also not with `--require-complete`.
3. Should it be listed when `DEPVIEWER_KOTLIN` chose the compiler? → Yes. The note says that the compiler comes from the override.
4. What is listed in a project with several modules, when one compiler reads all of them? → Each affected module: one note per declared version that differs, with its modules.
5. What do the reports say when depviewer cannot read which version the project uses? → That it is unknown, and which compiler read the code. Nothing fails.
6. Should the viewer show it? → In the tooltip of Kotlin in the header only, without the incomplete mark.
7. How important is it, and for which milestone? → Should, in m13.

After an independent review of the draft the agent asked four more questions:

8. What does the entry advise? → What fits the case. With an override: unset or change `DEPVIEWER_KOTLIN`. With different versions in one project: that one compiler reads all modules, without a suggestion. For an unknown version: set `DEPVIEWER_KOTLIN` to the project's version. Otherwise: build once.
9. Which version counts when a module finds several, such as 2.2 in its own build file and 2.4 in the root or `buildSrc`? → The nearest one to the module's folder.
10. What does `check --model` say for a model of v0.6 or earlier? → The text report says nothing. The JSON has `null` for "not recorded".
11. Are the agent's additions wanted: the entry in the scan's output, the JSON of `query`, MCP and the model, none for skipped Kotlin code, and "version unknown" for a folder of Kotlin files without any build file? → Yes, all.

The second review found that the scan itself takes the newest of all declarations up to the root of the project, which contradicts answer 9:

12. How should this be solved? → The scan uses the nearest declaration of each module too. The newest supported one among the modules then reads the code. This is built together with the report, and FR-052 gets a sentence on it.

On the same day the maintainer agreed to remove the sentence "The open Issues about analysis by name are still decided one by one" from the page of FR-052, because these Issues are closed, and confirmed that the requirement itself has not changed.
