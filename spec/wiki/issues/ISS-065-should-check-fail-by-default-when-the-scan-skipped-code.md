---
id: ISS-065
type: issue
title: Should check fail by default when the scan skipped code?
status: resolved
created: 2026-12-22
updated: 2026-12-23
sources: []
related: ["[[FR-145-report-the-gaps-of-a-scan-in-check]]", "[[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]]", "[[CC-006-exactness-before-completeness]]"]
tags: [issue]
severity: major
kind: question
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-23
---

# Should check fail by default when the scan skipped code?

**What's unresolved.** [[FR-145-report-the-gaps-of-a-scan-in-check]] reports the gaps of a scan, but `check` still exits 0 without `--require-complete`. Is that the right default before 1.0?

**Affects.** [[FR-145-report-the-gaps-of-a-scan-in-check]], [[GOAL-002-teams-hold-new-code-to-their-architecture-in-ci]], [[CC-006-exactness-before-completeness]], [[FR-007-skip-a-language-whose-toolchain-is-missing]].

**Context / evidence.**
- The maintainer chose the opt-in on 2026-12-22 ([[SRC-067-chat-gaps-in-a-scan]]). This Issue asks to look at that choice again, because the default is hard to change after 1.0.
- Tested on 2026-12-22 at commit `787e015`: `check` on a project with one Dart package and a `forbid` rule, on a machine without a Dart SDK, reports 0 types and exits 0.
- [[FR-007-skip-a-language-whose-toolchain-is-missing]] stops the scan when no JDK is found, because "a scan or check without them would look clean". The same holds for the other languages.
- Errors are different from skipped code. Java counts errors for references to Kotlin, which are expected.

**Options.**
1. Exit 2 when an input was skipped or skipped inputs are unknown, unless the user passes `--allow-incomplete`. Errors fail the check only with `--require-complete`. (Recommended: CI then cannot pass on code it did not see.) A CI job without the toolchain of a language needs the new option, and [[FR-145-report-the-gaps-of-a-scan-in-check]] changes before it is built.
2. Keep the opt-in of [[FR-145-report-the-gaps-of-a-scan-in-check]]. No CI job changes, but a team has to know the option to be protected.

**Resolution.** The maintainer chose option 1 on 2026-12-23 ([[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]). [[FR-145-report-the-gaps-of-a-scan-in-check]] now fails the check when code was skipped, unless the user passes `--allow-incomplete`.
