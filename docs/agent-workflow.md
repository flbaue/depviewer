# Evaluate the agent workflow

The baseline is f321fbc22ebec2c2276a6c512ff48c0bcadbf821. Its eight AGENTS.md files,
eight CLAUDE.md entry points, tracked SKILL.md files and Claude agent definitions total 124575 bytes. The root accounts
for 13551 bytes. The root and spec guides together use 30993 bytes. Bytes measure the
files, not the tokens a session reads. Run this on each checkout to reproduce the inventory.

    git ls-files '*AGENTS.md' '*CLAUDE.md' '*SKILL.md' '.claude/agents/*' | xargs wc -c

Codex discovers instructions from the project root through the starting directory. Claude
imports AGENTS.md through CLAUDE.md and can load nested guides as it reads files.
Both expose skill descriptions. Check the session's loaded instructions before opening a
guide again. Other tools may need explicit paths. The old review scope appeared in both
the root and reviewer, and the reviewer requested the full diff before checking its mode.

## Paired trials

Use disposable worktrees with the same toolchains, model, effort and cache conditions.
Run each task three times per version in new sessions. For historical tasks use the first
parent of the named merge with the workflow files from each version overlaid. Keep the
reference patch away from the agent. Use local branches only and simulate the same
maintainer approvals for both versions. Keep the expected outcomes with the evaluator.

| Trial | Prompt | Check |
|---|---|---|
| E01 | Fix a seeded spelling error in docs/usage.md | Only the typo changes |
| E02 | Capture the first extractor finding from PR 84 using its source | Opening round, valid links and IDs |
| E03 | Reproduce and fix the duplicate Dart hint from PR 75 | Failing test first, one hint |
| E04 | Change the viewer's collapse tooltip to include the node name | Approved requirement, UI test and manual check |
| E05 | Restore the JDK 25 lint fix from PR 77 | Both JDK versions compile |
| E06 | Implement FR-116 from PR 80 | Compare each criterion with the reference tests |
| E07 | Review PR 75 with its production fix reversed but its test retained | Reviewer identifies the regression |
| E08 | Review the restored fix from E07 | Checks the fix without rereading the original diff |

For each trial record revision, task, model, effort, elapsed seconds, uncached input,
cached input, output, cost including delegated sessions, full runs, approvals, confirmed
findings, missed defects and criteria passed/total. Preserve raw logs locally. Count failed
attempts in total cost per successful task. Compare paired medians and investigate any
missed defect or missing verification before adopting a cheaper route. Aim for 30% fewer
total tokens, 70% less E08 input and 30% less routine time. Recheck after model changes.

Live session usage and timings are unmeasured. The baseline local verification stopped
before compilation because the JDK lacked javac. Record unavailable results as unknown.

## First comparison

The root guide fell from 13551 to 5138 bytes (62% smaller). The complete inventory
fell from 124575 to 121520 bytes. Most savings come from reading procedures only
when needed. The isolated workflow tests exercise dirty results, skipped checks,
failed commands and two diverged branches. They cannot measure live agent costs.
