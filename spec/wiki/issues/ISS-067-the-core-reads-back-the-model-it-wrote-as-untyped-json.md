---
id: ISS-067
type: issue
title: The core reads back the model it wrote as untyped JSON
status: open
created: 2026-12-22
updated: 2026-12-26
sources: []
related: ["[[BB-016-go-scanner-core]]", "[[QR-003-the-check-takes-about-as-long-as-a-scan]]"]
tags: [issue]
severity: minor
kind: gap
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The core reads back the model it wrote as untyped JSON

**What's unresolved.** `check` and `query` write their own scan to a temporary file and parse it again, and the rules work on generic JSON values. Should the core keep one typed model instead?

**Affects.** [[BB-016-go-scanner-core]], [[QR-003-the-check-takes-about-as-long-as-a-scan]].

**Context / evidence.**
- `scanTemp` writes the file and `loadModel` parses it (`internal/cli/check.go:404` and `368`). A scan that shows an architecture file, which every scan does that finds one ([[FR-157-show-the-architecture-on-every-scan]]), parses its own output too (`internal/arch/embed.go:12`).
- `arch` reads nodes as generic objects through string keys (`internal/arch/graph.go:30`, `internal/arch/resolve.go:48`), so the compiler does not check field names or types.
- Measured on 2026-12-22 at commit `787e015` with `check --model`, one run each, on copies of the model of `test/gen_large.py`: 285,000 edges (14 MB) took 1.5 s and 305 MB of memory, 570,000 edges (28 MB) took 3.1 s and 657 MB. The figures include the rules. They do not show that [[QR-003-the-check-takes-about-as-long-as-a-scan]] is missed.

**Options.**
1. Use one typed model in memory for scan, rules, queries and output, and decode JSON only for `--model` and `--before`. (Recommended, mainly because the compiler then checks the fields.) The output stays the same, which the regression comparison can show.
2. Keep the generic values and only pass the scan's model on in memory. It saves the temporary file and the parsing, not the untyped access.
3. Keep it. The speed is acceptable today.

**Resolution.** Open.
