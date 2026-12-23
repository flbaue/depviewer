---
id: SRC-067
type: source
title: "Chat: Gaps in a scan"
status: ingested
created: 2026-12-22
updated: 2026-12-22
tags: [source]
source-type: transcript
origin: "raw/ingested/2026-12-22-gaps-in-a-scan.md"
captured: "2026-12-22"
sha256: f339bb890fcd295ee2eca6160065b6e492bd6eac1ad56f1d9ecd531d355526fe
ingested-pages: ["[[FR-145-report-the-gaps-of-a-scan-in-check]]", "[[DT-026-complete]]", "[[RDM-016-m10-answers-at-a-glance]]", "[[ISS-033-how-should-checks-report-incomplete-go-coverage]]"]
---

# Chat: Gaps in a scan

The maintainer's decisions on how `check` reports what its scan left out ([[ISS-033-how-should-checks-report-incomplete-go-coverage]]).

## Closing round
1. Which exit code does `--require-complete` return for an incomplete scan? → 2, like a failed scan, also when there are violations (recommended option).
2. Which release? → [[RDM-016-m10-answers-at-a-glance]] (recommended option). Moved to [[RDM-020-m13-edit-mode]] on 2026-12-23 ([[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]], answer 6).
3. What does `--require-complete` do with a model from an earlier version, which does not say what was skipped? → It exits 2 and says that skipped inputs are unknown (recommended option).
4. And together with `--fail-on never`? → It exits 2 on an incomplete scan, because `--fail-on` is about violations (recommended option).
5. Are excluded folders a gap? → No, the user chose to leave them out (recommended option).

## Decisions in the opening round
- What counts as a gap? → Skipped modules and languages, languages with errors and the known limits of an extractor (recommended option).
- Does a gap change the exit code? → Only with a new option. Known limits never do (recommended option). Replaced on 2026-12-23 for skipped inputs ([[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]], answer 7).
- What is the option called? → `--require-complete` (recommended option).
- Where do the gaps appear? → In the text, JSON and SARIF reports of `check`, not in the viewer (recommended option).
- Priority? → `Should` (recommended option).
