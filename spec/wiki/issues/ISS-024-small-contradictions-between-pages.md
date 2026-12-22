---
id: ISS-024
type: issue
title: Small contradictions between pages
status: resolved
created: 2026-12-11
updated: 2026-12-22
sources: []
related: ["[[EIF-003-node-js-with-the-typescript-compiler]]", "[[EIF-004-dart-sdk-with-the-dart-analyzer]]", "[[EIF-001-scanned-code-base]]", "[[CC-005-spec-first-then-test-driven]]", "[[DT-022-toolchain]]", "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[CC-009-fragment-format]]", "[[CC-002-extractor-contract]]", "[[CON-010-extractors-pin-their-dependencies]]", "[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[QR-006-internal-refactors-do-not-change-the-output]]"]
tags: [issue]
severity: minor
kind: contradiction
category: content
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Small contradictions between pages

**What's unresolved.** In each item below two pages disagree. Each item names what the proposed fix rests on: the code, a delivered requirement, the conventions or another page.

**Affects.**
1. [[EIF-003-node-js-with-the-typescript-compiler]] and [[EIF-004-dart-sdk-with-the-dart-analyzer]], line 15, have `format: process arguments`. [[CC-002-extractor-contract]] (line 29) says that the core "writes a JSON file and passes its path as the only argument", and [[EIF-007-go-toolchain-with-go-packages]] has `format: request file`. Basis: the code writes a request file and passes its name (`internal/toolchain/run.go:69-81`). Fix: `request file`.
2. [[EIF-001-scanned-code-base]], line 25, names the build markers `pom.xml`, `package.json` and `pubspec.yaml`. [[FR-002-find-modules-by-their-build-markers]] has `src/{main,test}/{java,kotlin}`, `package.json`, `pubspec.yaml` and `go.mod`, where `pom.xml` only gives the name. Basis: the delivered FR-002. Fix: use FR-002's list.
3. [[CC-005-spec-first-then-test-driven]], line 32: "Update the page status and the user docs". But `custom/conventions.md` says that only the human promotes, and that `delivery` says whether a page is built. Basis: `custom/conventions.md`, which wins over other rules. Fix: "Set `delivery` and update the user docs".
4. [[DT-022-toolchain]], line 21: "the order override, project, `PATH`, pinned download". [[FR-010-choose-the-toolchain-in-a-fixed-order]] uses the project's toolchain only with `--trust-project`. Basis: FR-010, delivered with that condition since [[FR-105-run-the-projects-build-only-when-trusted]]. Fix: add the condition.
5. [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] (a draft), line 31, uses the project's Kotlin version from the Kotlin plugin, with no `--trust-project` condition. That disagrees with FR-010 and [[CON-014-a-scan-runs-no-code-of-the-scanned-project]]. Also, [[CON-003-no-network-access-during-a-scan]] allows a download only of a pinned toolchain. Needs a decision: does the declared version need `--trust-project`, and where does its compiler come from?
6. [[CC-009-fragment-format]] is `state: current` with `superseded-by: [[CC-002-extractor-contract]]`, but CC-002 (line 25) says it extends CC-009. Basis: CC-002's text. Fix: drop `superseded-by` and link the two pages through `related:`.
7. Settled on 2026-12-22: the maintainer chose to say what CI tests. [[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]] and [[CON-010-extractors-pin-their-dependencies]] now both say that only Go runs with several versions.
8. [[QR-006-internal-refactors-do-not-change-the-output]], line 27: the measure covers "Java- and Kotlin-only scans …, ignoring `generated` and the new `analysis` field", which is the case of the jvm move. Rule 3 of the root `AGENTS.md` applies QR-006 to every refactor and ignores only `generated`. Basis: the root `AGENTS.md`. Fix: generalise the measure.
9. [[RS-003-an-agent-checks-its-own-change-and-explains-a-violation]] has a step from [[BB-016-go-scanner-core]] to [[BB-014-query-commands]], but BB-016 does not list BB-014 in `uses:`. BB-014 has `uses: []` although its text needs its parent, while [[BB-015-mcp-server]] lists the parent. Basis: `internal/cli/query.go` calls `internal/query`, which calls `internal/arch`. Fix: BB-016 uses BB-014, and BB-014 uses BB-016, as BB-015 does.
10. [[RS-001-scan-a-mixed-repository-into-one-viewer-file]] scans a mixed repository, but has no step for [[BB-017-go-extractor]], which BB-016 uses. Basis: the delivered [[FR-053-analyse-go]]. Fix: add the step.
11. [[QR-010-every-delivered-viewer-requirement-has-an-automated-ui-scenario]] lists the viewer requirements that need a scenario as FR-014 to FR-024 and FR-068. Delivered since or left out: [[FR-041-show-pattern-assignments-as-by-pattern]], [[FR-042-mark-arcs-that-violate-a-rule]], [[FR-043-keep-rules-and-patterns-on-export]], [[FR-094-guide-first-time-users-in-the-viewer]], [[FR-107-carry-saved-views-over-to-the-renamed-android-module]] and [[FR-119-count-errors-per-language-and-mark-incomplete-languages]]. All six have scenarios in `test/ui/`. Fix: name no list, "each delivered requirement with BB-013 in `building-blocks:`".
12. [[DN-007-depviewer-process]] connects to [[EIF-006-package-registries]], but [[DN-008-go-process]] has `connects: []`. Basis: [[EIF-006-package-registries]], which says that Go downloads modules and toolchains with `--trust-project`. Fix: connect DN-008 to EIF-006.

**Context / evidence.** Found by the inspect of 2026-12-11, items 9 to 12 by that of 2026-12-22. Item 5 needs a decision. For items 6 and 8, either side can be the one that stays.

**Options.**
1. Apply the proposed fixes, and decide item 5 in the Resolve run — recommended: the fixes are small, and each rests on the basis it names.
2. For item 6, treat CC-002 as the replacement of CC-009, and set CC-009 to `state: outdated` — CC-002 then has to carry the fragment format itself.
3. For item 8, keep QR-006's measure for the jvm move, and narrow rule 3 of `AGENTS.md` or add a quality requirement for other refactors — the wiki then has no general measure for refactors.

**Resolution.** The maintainer chose option 1 on 2026-12-22, when they accepted the recommendations on all open Issues. All fixes above are applied. For item 5, the declared Kotlin version is read without `--trust-project`, because reading it runs no code of the project, and only a compiler that depviewer pins runs. [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] says so. For item 6, [[CC-009-fragment-format]] stays the page of the format, and [[CC-002-extractor-contract]] extends it.
