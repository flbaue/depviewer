# Design review of m13

Source: chat between the maintainer and Claude on 2026-12-31, while Claude drew the designs for the requirements of m13. Drafted by the agent.

## Background

Claude drew the screens of edit mode and of the read-only viewer, for the requirements still to build and for those built before they had a design. The canvases are private to the maintainer:

- the forms of FR-152: https://claude.ai/artifact/PqcAAEhXvocxiE4KUhVCCa
- the other flows of m13: https://claude.ai/artifact/9JC9K5AmBofPg2fpwNcDsb

Two gaps showed up:

- `depviewer edit --baseline <file>` exits 2 when the file does not exist, so edit mode cannot write a first baseline. No requirement says what should happen.
- FR-153 shows the changes of a save conflict in a section of its own, above the tree. FR-158 adds a list for the same kind of changes.

## Answers to the agent's questions

1. Edit mode with `--baseline` and a missing file: should the app open and write the file only with *Accept current violations*? → OK if no other requirement defines it. It should be clarified. Claude searched the wiki, the docs and the code and found no such requirement.
2. Should a save conflict use the list of FR-158 instead of its own section? → Sounds good.

The maintainer then asked for designs of the steps that are already built, marked so that they are revisited, and for a final design review step for m13.

3. Should a pull request add the review step to the roadmap entry of m13, with the new wording of FR-150, FR-153 and FR-154? → Yes.
4. FR-153 changes in two points: each answer becomes its own undo step, and a change that depends on another names it right away. Is that OK? → Yes.
