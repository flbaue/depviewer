---
id: ISS-020
type: issue
title: Delivered requirements still state what later requirements changed
status: resolved
created: 2026-12-11
updated: 2026-12-24
sources: []
related: ["[[FR-001-scan-a-code-base-into-one-model]]", "[[FR-051-analyse-more-languages]]", "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[FR-054-analyse-c]]", "[[FR-055-analyse-python]]", "[[FR-056-analyse-swift]]", "[[FR-071-ship-the-scanner-core-as-one-go-binary]]", "[[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]", "[[ISS-177-delivered-requirements-miss-what-later-changes-replaced]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Delivered requirements still state what later requirements changed

**What's unresolved.** Later requirements changed what some delivered requirements say, but those pages were left as they were, so that their delivery would not be marked outdated. A reader of one of those pages alone sees the old behaviour. Some hierarchy lists and open points have also fallen behind.

**Affects.**
- [[FR-009-write-the-viewer-or-the-model]] (lines 35 and 36) and [[FR-036-provide-the-check-command-and-its-exit-codes]] (line 31) use `./depviewer`. [[FR-108-build-depviewer-from-a-clone-like-a-release]] deleted the wrapper script, and its criterion says that no doc names `./depviewer`.
- FR-036, line 31: the synopsis offers `--format text|json` without `sarif` ([[FR-049-report-violations-as-sarif]]). It also leaves out the options that `docs/usage.md:93-96` lists. Exit code 2 covers "invalid arguments, rules file or model", but [[FR-007-skip-a-language-whose-toolchain-is-missing]] (line 31) and [[CC-002-extractor-contract]] say that `check` also exits 2 when the scan fails.
- [[FR-045-query-dependents-dependencies-paths-and-cycles]], line 31: the scan options listed are `--cp`, `--no-tests` and `--title`. `internal/cli/cli.go:230-232` and `docs/usage.md:317` add `--classes` and `--trust-project`.
- [[FR-072-scan-with-the-go-core]], line 31, says `DEPVIEWER_HOME/build/depviewer-classes`. The code uses `build/depviewer.jar` (`internal/cli/cli.go:294`).
- [[FR-075-replace-the-java-core-with-the-binary]], line 31, keeps [[BB-001-depviewer-wrapper-script]] for contributors, and its criteria on lines 35 to 37 name `./depviewer` and `src/depviewer/`. Neither exists any more.
- [[FR-076-build-release-binaries-for-six-platforms]], line 31: "tag `release`, which only CI uses". `scripts/build.sh:19` sets the tag too, and `embed_nojvm.go` is behind a tag as well. Line 56 says "Children: none", but [[FR-098-remove-old-cache-folders]] has FR-076 as its `parent:`.
- Settled on 2026-12-22: [[FR-071-ship-the-scanner-core-as-one-go-binary]]: line 31 says "a future Go extractor". Line 42 lists five slices, without FR-108, whose `parent:` is FR-071.
- Settled on 2026-12-22: [[FR-052-analyse-kotlin-with-the-kotlin-compiler]], [[FR-054-analyse-c]], [[FR-055-analyse-python]] and [[FR-056-analyse-swift]] have an open point that says "Order of the new languages is not decided, Go and C# …". But Go is delivered, and [[RDM-003-m7-more-languages]] schedules the rest.
- Settled on 2026-12-22: [[FR-001-scan-a-code-base-into-one-model]] lists [[BB-007-java-scanner]] and [[BB-008-kotlin-scanner]] as building blocks, but neither [[BB-011-jvm-extractor]] nor [[BB-017-go-extractor]]. [[FR-051-analyse-more-languages]] lists BB-011, but not BB-017, the block of its child [[FR-053-analyse-go]].
- [[FR-117-scan-java-and-kotlin-files-outside-every-source-root]], criterion 2: a scan of depviewer's repository has "the 14 files of `extractors/jvm/src/`". There are 18 since the Kotlin scanner was split (scanned on 2026-12-22). The criterion can say "every file" instead.

**Context / evidence.** FR-108, lines 33 and 37, names the statements of FR-072, FR-075 and FR-076 that it replaces. But FR-072, FR-075 and FR-076 do not point back to FR-108. The delivered requirements are linked from this text only, not in `related:`, because a back-link on them would set off a drift check.

**Options.**
1. Rewrite the delivered pages to describe today's behaviour — each edit marks them `outdated`, and the maintainer then confirms their delivery (see [[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]).
2. Keep delivered pages as the record of what was delivered, and add only a note "changed by" with a link to the later requirement — a note is a content change too, so it also sets off the drift check.
3. Fix now only the pages without a delivery (FR-001, FR-051, FR-052, FR-054 to FR-056, FR-071), and treat the delivered ones, FR-076's children list included, with option 1 or 2 — recommended, because these edits set off no drift check. FR-001, FR-051 and FR-071 are `accepted`, so a substantive edit sets them back to `review`.

**Resolution.** The maintainer chose option 3 on 2026-12-22, when they accepted the recommendations on all open Issues. The pages without a delivery are up to date: [[FR-001-scan-a-code-base-into-one-model]], [[FR-051-analyse-more-languages]], [[FR-052-analyse-kotlin-with-the-kotlin-compiler]], [[FR-054-analyse-c]], [[FR-055-analyse-python]], [[FR-056-analyse-swift]] and [[FR-071-ship-the-scanner-core-as-one-go-binary]]. For the delivered pages the maintainer chose option 2 on 2026-12-22: [[FR-009-write-the-viewer-or-the-model]], [[FR-036-provide-the-check-command-and-its-exit-codes]], [[FR-045-query-dependents-dependencies-paths-and-cycles]], [[FR-072-scan-with-the-go-core]], [[FR-075-replace-the-java-core-with-the-binary]], [[FR-076-build-release-binaries-for-six-platforms]], [[FR-117-scan-java-and-kotlin-files-outside-every-source-root]] have a note "Changed since delivery". The notes set off the drift check, so these pages are `outdated` until the maintainer confirms them ([[ISS-018-do-the-drifted-requirements-still-describe-what-was-delivere]]).
