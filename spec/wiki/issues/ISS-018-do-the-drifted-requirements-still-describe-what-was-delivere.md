---
id: ISS-018
type: issue
title: Do the drifted requirements still describe what was delivered?
status: open
created: 2026-12-11
updated: 2026-12-11
sources: []
related: ["[[FR-002-find-modules-by-their-build-markers]]", "[[FR-008-resolve-library-types-from-the-classpath]]", "[[FR-010-choose-the-toolchain-in-a-fixed-order]]", "[[FR-011-record-the-provenance-of-every-language-and-module]]", "[[FR-053-analyse-go]]", "[[FR-068-show-the-kind-and-language-of-every-row]]", "[[FR-077-explain-each-command-in-its-help]]", "[[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]]", "[[FR-099-keep-classes-with-the-same-name-in-different-modules]]", "[[FR-109-load-go-modules-without-running-the-projects-code]]", "[[FR-110-find-go-modules-packages-and-files]]", "[[FR-111-map-go-declarations-to-model-elements]]", "[[FR-112-derive-go-dependencies-from-the-type-checker]]", "[[ISS-020-delivered-requirements-still-state-what-later-requirements-c]]"]
tags: [issue]
severity: major
kind: question
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Do the drifted requirements still describe what was delivered?

**What's unresolved.** The text of 13 delivered requirements changed after their delivery was last checked, so `delivery.py` marks them `delivery: outdated`. Only the maintainer may confirm that a change leaves the delivered behaviour as it was.

**Affects.** [[FR-002-find-modules-by-their-build-markers]], [[FR-008-resolve-library-types-from-the-classpath]], [[FR-010-choose-the-toolchain-in-a-fixed-order]], [[FR-011-record-the-provenance-of-every-language-and-module]], [[FR-053-analyse-go]], [[FR-068-show-the-kind-and-language-of-every-row]], [[FR-077-explain-each-command-in-its-help]], [[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]], [[FR-099-keep-classes-with-the-same-name-in-different-modules]], [[FR-109-load-go-modules-without-running-the-projects-code]], [[FR-110-find-go-modules-packages-and-files]], [[FR-111-map-go-declarations-to-model-elements]], [[FR-112-derive-go-dependencies-from-the-type-checker]].

**Context / evidence.** `python3 _system/scripts/delivery.py` prints each diff. The changes:

- Only `status` from `draft` to `accepted`: FR-053, FR-110, FR-111, FR-112.
- The same promotion plus one sentence: FR-109 now says that the other modules of a `go.work` that lists a too-new module load alone. The Go implement run wrote it and tested it.
- Go added during the Go implement run: FR-002 (the `go.mod` marker), FR-068 (the "GO" badge).
- `--trust-project` named after FR-105 was delivered: FR-010 (the project's toolchain only with the option, also in the first criterion), FR-011 (`trusted: true` in `analysis`).
- FR-008: the entries of `target/classpath.txt` from FR-106 go on the classpath.
- FR-099: the open-points note says that FR-101 "can" limit the javac runs, no longer "will".
- Links only: FR-010 gained [[CC-002-extractor-contract]] and [[SOL-002-each-language-is-analysed-by-its-own-toolchain]] in `related:`, FR-011 gained [[CC-006-exactness-before-completeness]]. FR-077 and FR-078 gained [[SRC-050-chat-strategic-product-review]] in `sources:`. Every page also has a new `updated:` date.
- FR-077 and FR-078 have been `outdated` since 2026-12-07, when their text gained `describe`, `mcp` and a fifth query command. The code already meets the new text. `internal/cli/cli.go:147` prints `unknown command "<argument>" (check, query, describe, mcp, or a folder to scan)`, and `internal/cli/misuse_test.go:35` tests it. `internal/cli/help.go:104-109` names the five query commands, but `TestQueryHelp` does not check `allowed`.

**Options.**
1. Confirm, one requirement at a time, that the meaning is unchanged or that the code meets the new text, then restore `implemented` with a new `delivery-checked` — recommended for the status-only changes and for FR-077 and FR-078.
2. Run a `sys42-implement` verify run for the requirements whose text changed — evidence per criterion, one PR.
3. Leave them `outdated` until an implement run touches them — the claims stay unconfirmed.

**Resolution.**
