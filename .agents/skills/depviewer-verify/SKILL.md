---
name: depviewer-verify
description: Select and run checks for a depviewer change before review and after fixes.
---

# Verify by risk

Use the highest applicable row, round up when uncertain and explain omitted checks.
Always validate touched links, wiki changes with wiki and sizes, and altered automation
with its own positive and negative tests. CI still runs its selected jobs.

| Risk | Scope | Checks | Review |
|---|---|---|---|
| R0 | Typo or comment | Inspect diff and links, sizes | Light |
| R1 | Docs or wiki | Examples, wiki, sizes | Light |
| R2 | Scripts, CI, agents | Affected steps and workflow tests, full for shared check changes | Standard |
| R3 | Local product behaviour | Reproduction, relevant steps, full and comparison | Standard |
| R4 | Scanner, extractor, model | R3 plus fixtures and contract checks | Deep |
| R5 | Trust, compatibility, persisted formats | R4 plus negative and compatibility cases | Deep |

CC-005 requires full checks and comparison for features and behaviour changes.
Scanner refactors also need both. For viewer changes run UI scenarios and manually
try build/fixture.html in a browser. Add a Playwright scenario for each delivered UI
requirement. Update fixture assertions in the same commit as intentional output changes.

Use scripts/check.sh --list and selected steps while working. Run scripts/check.sh
without arguments for full coverage. Use python3 -I scripts/check-report.py with the
same step names for compact evidence. Inspect failures and skips before claiming coverage.
Use DEPVIEWER_CHECK_NETWORK=1 for the network case. Strict mode fails on skips.
Activate version managers first. Run one check per clone because steps share build/.
Use separate git worktrees for parallel work. Keep long logs in build/.

After fixes rerun affected checks and the final required suite for changed inputs.
Reuse local or CI evidence only for the same clean revision, coverage, tool versions,
configuration, fixtures and environment. Check ignored inputs too. If uncertain rerun.
A review without changes needs no repeat run.
