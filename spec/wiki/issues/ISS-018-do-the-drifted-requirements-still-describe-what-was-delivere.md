---
id: ISS-018
type: issue
title: Do the drifted requirements still describe what was delivered?
status: in-progress
created: 2026-12-11
updated: 2027-01-02
sources: []
related: ["[[FR-002-find-modules-by-their-build-markers]]", "[[FR-008-resolve-library-types-from-the-classpath]]", "[[FR-010-choose-the-toolchain-in-a-fixed-order]]", "[[FR-011-record-the-provenance-of-every-language-and-module]]", "[[FR-053-analyse-go]]", "[[FR-068-show-the-kind-and-language-of-every-row]]", "[[FR-077-explain-each-command-in-its-help]]", "[[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]]", "[[FR-099-keep-classes-with-the-same-name-in-different-modules]]", "[[FR-109-load-go-modules-as-the-user-s-environment-says]]", "[[FR-110-find-go-modules-packages-and-files]]", "[[FR-111-map-go-declarations-to-model-elements]]", "[[FR-112-derive-go-dependencies-from-the-type-checker]]", "[[ISS-020-delivered-requirements-still-state-what-later-requirements-c]]"]
tags: [issue]
severity: major
kind: question
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Do the drifted requirements still describe what was delivered?

**What's unresolved.** The text of 41 delivered requirements changed after their delivery was last checked, so `delivery.py` marks them `delivery: outdated`: 13 by 2026-12-11, 25 more by 2026-12-22 and 3 more by 2026-12-23. Only the maintainer may confirm that a change leaves the delivered behaviour as it was.

**Affects.** [[FR-002-find-modules-by-their-build-markers]], [[FR-008-resolve-library-types-from-the-classpath]], [[FR-010-choose-the-toolchain-in-a-fixed-order]], [[FR-011-record-the-provenance-of-every-language-and-module]], [[FR-053-analyse-go]], [[FR-068-show-the-kind-and-language-of-every-row]], [[FR-077-explain-each-command-in-its-help]], [[FR-078-reject-misuse-of-the-command-line-with-exit-code-2]], [[FR-099-keep-classes-with-the-same-name-in-different-modules]], [[FR-109-load-go-modules-as-the-user-s-environment-says]], [[FR-110-find-go-modules-packages-and-files]], [[FR-111-map-go-declarations-to-model-elements]], [[FR-112-derive-go-dependencies-from-the-type-checker]].

**Context / evidence.** `python3 _system/scripts/delivery.py` prints each diff. The changes:

- Only `status` from `draft` to `accepted`: FR-053, FR-110, FR-111, FR-112.
- The same promotion plus one sentence: FR-109 now says that the other modules of a `go.work` that lists a too-new module load alone. The Go implement run wrote it and tested it.
- Go added during the Go implement run: FR-002 (the `go.mod` marker), FR-068 (the "GO" badge).
- `--trust-project` named after FR-105 was delivered: FR-010 (the project's toolchain only with the option, also in the first criterion), FR-011 (`trusted: true` in `analysis`).
- FR-008: the entries of `target/classpath.txt` from FR-106 go on the classpath.
- FR-099: the open-points note says that FR-101 "can" limit the javac runs, no longer "will".
- Links only: FR-010 gained [[CC-002-extractor-contract]] and [[SOL-002-each-language-is-analysed-by-its-own-toolchain]] in `related:`, FR-011 gained [[CC-006-exactness-before-completeness]]. FR-077 and FR-078 gained [[SRC-050-chat-strategic-product-review]] in `sources:`. Every page also has a new `updated:` date.
- FR-077 and FR-078 have been `outdated` since 2026-12-07, when their text gained `describe`, `mcp` and a fifth query command. The code already meets the new text. `internal/cli/cli.go:152` prints the message that the page quotes, and `internal/cli/misuse_test.go:35` tests it. `internal/cli/help.go:104-109` names the five query commands, but `TestQueryHelp` does not check `allowed`.

**Added on 2026-12-22.** These 25 pages are linked here only, because a back-link would be one more drift.

- **Built on 2026-12-22, delivery not confirmed yet:** [[FR-027-select-code-by-patterns]] gained the criterion that `module:@acme/core` selects a scoped npm module ([[ISS-028-selectors-cannot-name-npm-scoped-modules]]). The core now reads the `@` as part of the name, and `TestSelectorsAt` and the steps `ts` and `init` of `scripts/check.sh` test it.
- **Text and code changed when the open Issues were resolved on 2026-12-22:** [[FR-003-analyse-java-with-the-jdk-compiler]], [[FR-061-resolve-kotlin-names-in-a-fixed-order]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]], [[FR-066-derive-dart-dependencies-from-the-analyzer]], [[FR-111-map-go-declarations-to-model-elements]] and [[FR-112-derive-go-dependencies-from-the-type-checker]]. Text only: [[FR-039-accept-existing-violations-in-a-baseline]] and [[FR-060-map-kotlin-declarations-to-model-elements]] now state a limit they already had.
- **Only links to Issues in `related:`:** [[FR-003-analyse-java-with-the-jdk-compiler]], [[FR-032-report-cycles-as-violations]], [[FR-038-report-violations-as-versioned-json]], [[FR-050-check-only-the-files-a-change-touches]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]], [[FR-065-map-dart-declarations-to-model-elements]], [[FR-066-derive-dart-dependencies-from-the-analyzer]], [[FR-080-mark-the-new-dependencies-of-a-grown-cycle]].
- **Only a pointer to a later requirement, with its source or an Issue link:** [[FR-014-roll-up-dependencies-of-collapsed-rows]], [[FR-015-levelize-and-sort-siblings]], [[FR-016-highlight-cycles]], [[FR-017-show-details-and-jump-to-references]], [[FR-018-find-elements-by-name]], [[FR-022-create-views-and-nested-groups]], [[FR-039-accept-existing-violations-in-a-baseline]], [[FR-042-mark-arcs-that-violate-a-rule]], [[FR-094-guide-first-time-users-in-the-viewer]]. The capture of the viewer redesign wrote them.
- **Text changed by a capture or Resolve run:** [[FR-023-assign-code-to-groups]] and [[FR-041-show-pattern-assignments-as-by-pattern]] (types and [[FR-132-group-types-independently-in-the-viewer]]), [[FR-105-run-the-projects-build-only-when-trusted]] (Go under `--trust-project`).
- **Text changed together with code:** [[FR-004-analyse-kotlin-by-name]] and [[FR-060-map-kotlin-declarations-to-model-elements]] (every source set, and values on the next line), [[FR-061-resolve-kotlin-names-in-a-fixed-order]] (guesses among property types), [[FR-085-propose-a-draft-architecture-file]] (order through files in the prefix, a kept `exclude` list).

**Added on 2026-12-23.** Three more pages, linked here only for the same reason:

- **Text changed for [[FR-087-edit-patterns-in-the-viewer]]:** [[FR-024-share-views-as-a-file]] and [[FR-043-keep-rules-and-patterns-on-export]] now say that `match` comes from the file and is exported unchanged unless the user edited it in the viewer.
- **Text changed after the delivery was recorded:** [[FR-141-label-the-arcs-and-rows-that-break-rules]] now says that all arcs of a broken `no-cycles` rule count when none points upward.

**Rechecked on 2026-12-23.** The PR that built [[FR-147-use-the-project-s-toolchain-on-every-scan]] rewrote [[FR-010-choose-the-toolchain-in-a-fixed-order]], [[FR-011-record-the-provenance-of-every-language-and-module]] and [[FR-109-load-go-modules-as-the-user-s-environment-says]], checked every criterion and recorded all three as `implemented`. It removed the option of [[FR-105-run-the-projects-build-only-when-trusted]]. The same PR took the option out of the text of [[FR-070-read-dependencies-from-compiled-classes]], [[FR-085-propose-a-draft-architecture-file]] and [[FR-106-read-what-an-existing-build-wrote]], so they are `outdated` too.

**Rechecked on 2026-12-24.** The PR that built [[FR-145-report-the-gaps-of-a-scan-in-check]] changed the text of [[FR-036-provide-the-check-command-and-its-exit-codes]] and [[FR-039-accept-existing-violations-in-a-baseline]], checked every criterion and recorded both as `implemented`. The PR that built [[FR-148-say-how-to-complete-a-scan]] did the same for [[FR-119-count-errors-per-language-and-mark-incomplete-languages]].

**Options.**
1. Confirm, one requirement at a time, that the meaning is unchanged or that the code meets the new text, then restore `implemented` with a new `delivery-checked` — recommended for the changes of status, links and pointers only, and for FR-077 and FR-078.
2. Run a `sys42-implement` verify run for the requirements whose text changed — evidence per criterion, one PR.
3. Leave them `outdated` until an implement run touches them — the claims stay unconfirmed.
4. For FR-027, build the open criterion as a small fix. Done on 2026-12-22.

**Resolution.** The maintainer confirmed on 2026-12-22 that the changes left the delivered behaviour of 16 requirements as it was, and their delivery is `implemented` again: FR-014, FR-015, FR-016, FR-017, FR-018, FR-022, FR-032, FR-038, FR-042, FR-050, FR-065, FR-077, FR-078, FR-080, FR-094 and FR-099. The diff of each page since its last check was read first: links, pointers and `status`, and the two texts of FR-077 and FR-078, which the built program meets. The other 22 need a verify run with evidence per criterion (option 2), and so do the seven pages that got a note for [[ISS-020-delivered-requirements-still-state-what-later-requirements-c]].

A verify run on 2026-12-22 at commit `9ed1156` checked every criterion of [[FR-085-propose-a-draft-architecture-file]] and of [[FR-117-scan-java-and-kotlin-files-outside-every-source-root]], one of the seven pages with a note. The maintainer confirmed the results, and both are `implemented` again. Criterion 2 of FR-117 now asks for every Java file instead of 14, so its note is gone.

A verify run on 2027-01-02 at commit `b0286e18` checked [[FR-002-find-modules-by-their-build-markers]], [[FR-003-analyse-java-with-the-jdk-compiler]], [[FR-008-resolve-library-types-from-the-classpath]], [[FR-027-select-code-by-patterns]], [[FR-045-query-dependents-dependencies-paths-and-cycles]], [[FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker]], [[FR-068-show-the-kind-and-language-of-every-row]], [[FR-076-build-release-binaries-for-six-platforms]], [[FR-111-map-go-declarations-to-model-elements]], [[FR-112-derive-go-dependencies-from-the-type-checker]] and [[FR-141-label-the-arcs-and-rows-that-break-rules]]. All 54 criteria passed, and the maintainer confirmed the results. Some sentences of two pages still say more than the code does. No criterion covers these gaps, and they stay open in their own Issues:

- FR-064: [[ISS-118-exported-destructured-constants-lose-their-file]], [[ISS-125-namespaces-and-mixin-calls-count-as-base-types]], [[ISS-126-some-typescript-externals-get-the-wrong-package-or-name]], [[ISS-139-calls-through-a-type-assertion-count-as-accesses]] and [[ISS-142-a-nocheck-comment-hides-unresolved-names-in-typescript]].
- FR-112: [[ISS-102-reading-an-embedded-go-field-gives-no-edge]], [[ISS-106-repeated-go-constants-lose-the-dependencies-of-their-group]], [[ISS-109-an-import-cycle-between-go-packages-loses-one-direction]] and [[ISS-111-some-go-references-get-the-wrong-edge-kind]].

The same run checked [[FR-066-derive-dart-dependencies-from-the-analyzer]], and its criterion 2 failed: `const .zero()` gives `access` to the constructor instead of `new` ([[ISS-154-dart-dot-shorthands-get-the-wrong-edge-kind]]). The maintainer decided that the code is wrong, not the criterion. The page stays `outdated` until that is fixed and checked.

The maintainer also confirmed on 2027-01-02 that the changes of [[FR-053-analyse-go]], [[FR-085-propose-a-draft-architecture-file]], [[FR-106-read-what-an-existing-build-wrote]] and [[FR-110-find-go-modules-packages-and-files]] left the delivered behaviour as it was. These four and the eleven above are `implemented` again.

Two more pages stay `outdated`: [[FR-072-scan-with-the-go-core]] and [[FR-075-replace-the-java-core-with-the-binary]]. Some of their criteria compare with the Java core or run the wrapper `./depviewer`. Both are gone, so no verify run can pass.
