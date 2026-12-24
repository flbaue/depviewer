# Use only the project's toolchain, also for Kotlin

Source: chat between the maintainer and Claude Code on 2026-12-24. Drafted by the agent at the maintainer's request. Quotes are the maintainer's own words. The numbered answers are options the maintainer chose from the agent's questions.

## The maintainer's words

- On Kotlin: "I think the ultimate goal is to replace the current Kotlin solution with a compiler based. It seams the customer name based approach just leads down a rabbit hole where we essentially build a language parser ourself, which we do not want"
- On the pinned Kotlin compiler: "Why should we need a download? We already decided this tool requires the project build tool chain"
- Asked whether FR-052 should use the project's own compiler, with no pinned version and no download: "yes, change FR-052 to use the project's Kotlin compiler"
- "Also maybe we need to better record the decision. Maybe an architecture decision record ?"
- On every language: "Essentially, we always use the projects (which we Analyse) tool chain. We define a range of supported tool chain versions, which we will have to keep uptodate"

The second and third replace answer 3 of the closing round of SRC-070, which kept the pinned Kotlin compiler.

## Answers to the agent's questions

1. Drop the pinned TypeScript download? → Yes.
2. Is the JDK of the environment good enough for Java, without reading which one the project declares? → Yes.
3. What does a scan do without a supported Kotlin compiler? → It skips only Kotlin. Java is still scanned.
4. Must CI test the oldest and newest supported version of every language? → Yes, and a regular job tries new releases.
5. Accept DR-004 now? → Yes.
6. What happens to the 18 open Kotlin Issues? → They stay open until the trial of FR-052.
7. Say in FR-062 that some Java references to Kotlin stay unresolved until FR-052? → Yes.
8. Support TypeScript 7 before the download goes? The agent found after answer 1 that projects on TypeScript 7 would be skipped. → Yes, TypeScript 7 first.
9. Approve the Kotlin compiler as a build dependency of the Java and Kotlin extractor? → Yes. Scans still run the project's own compiler, and depviewer ships and downloads none.
10. Accept the new text of DR-001 and FR-062? → Yes.
