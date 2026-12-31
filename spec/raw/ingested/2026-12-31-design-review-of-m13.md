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

A fresh review of the designs then found that "Accept" has three meanings: keep a change, take one into the draft, and accept violations.

5. Should the review of changes say *Keep change* and *Put back*, and the save conflict *Take into my draft* and *Leave out*, so that *Accept* is only used for the baseline? → The wording should be clear. The agent takes this as a yes to the wording it recommended.
6. Two proposals for a save conflict: when the user takes a rule that needs a group, the app names the group and then takes both. When the user leaves a change out, the app says that *Save* then undoes it in the file. Are both OK? → Yes.

## The wording that answer 3 approves

The agent had written it down before the question, in two documents of the maintainer's Claude project: `claude/m13-design-review.md` for the roadmap and `claude/m13-flows-design.md` for the requirements. In short:

- **Design review in the roadmap:** after FR-156 and before the tag. Every screen of edit mode and the viewer is compared with its design, in light, dark and on a phone. For each difference the maintainer decides: fix it, change the design, or write an Issue for a later release. The steps built before they had a design come first.
- **FR-150 and FR-154:** a missing baseline accepts nothing, the app says that it does not exist, and only *Accept current violations* writes it. A missing folder, or a file that cannot be read or is no baseline, exits 2. `check --baseline` still exits 2 for a missing file.
- **FR-153:** the list of FR-158 with *Accept*, *Reject*, *Take the file's* and *Keep mine*. Answer 5 replaces the first two words. Each answer is a step with undo. An answer that needs another one names it, so no invalid mix can arise.
