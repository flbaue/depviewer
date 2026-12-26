# Show the causes of an incomplete scan without a mouse

Source: chat between the maintainer and Claude Code on 2026-12-25, after the delivery of FR-164. Drafted by the agent. The answers are options the maintainer chose from the agent's questions.

## Background

The viewer names the causes of an incomplete scan, and what to try, only in the tooltip of the *incomplete* mark in the header. Keyboard and touch users cannot read them. When FR-164 put the Kotlin versions into the section Scan of the overview, the causes stayed in the tooltip. The viewer does not name skipped modules at all, for example the Dart code of a project when no Dart SDK is installed.

## Answers to the agent's questions

1. Should the causes also appear as text in the section Scan of the overview, like the Kotlin versions? → Yes, draft the plan.
2. Is this plan approved? → Yes.
   - FR-148 gets a new criterion: the section Scan shows each cause and what to try as visible text.
   - Each incomplete language lists its causes there, with the text of the tooltip. The tooltip stays.
   - Skipped modules are listed in the same section, with the reason and what to try.
   - UI tests come first and cover a language with errors, a skipped module, a complete scan and names with HTML. `docs/incomplete-results.md` is updated.
   - The scanner, the reports and the exit codes do not change.
   - The change of the requirement gets its own pull request, and the viewer follows after its merge.
