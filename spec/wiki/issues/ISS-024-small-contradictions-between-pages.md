---
id: ISS-024
type: issue
title: Small contradictions between pages
status: open
created: 2026-12-11
updated: 2026-12-11
sources: []
related: []
tags: [issue]
severity: minor
kind: contradiction
category: content
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# Small contradictions between pages

**What's unresolved.** In each pair below, two pages disagree, and in most of them the code shows which page is right. The proposed fix follows each item.

**Affects.**
1. [[EIF-003-node-js-with-the-typescript-compiler]] and [[EIF-004-dart-sdk-with-the-dart-analyzer]], line 15, have `format: process arguments`. [[CC-002-extractor-contract]] (line 29) says that the core "writes a JSON file and passes its path as the only argument", and [[EIF-007-go-toolchain-with-go-packages]] has `format: request file`. Fix: `request file`.
2. [[EIF-001-scanned-code-base]], line 25, names the build markers `pom.xml`, `package.json` and `pubspec.yaml`. [[FR-002-find-modules-by-their-build-markers]] has `src/{main,test}/{java,kotlin}`, `package.json`, `pubspec.yaml` and `go.mod`, where `pom.xml` only gives the name. Fix: use FR-002's list.
3. [[CC-005-spec-first-then-test-driven]], line 32: "Update the page status and the user docs". But `custom/conventions.md` says that only the human promotes, and that `delivery` says whether a page is built. Fix: "Set `delivery` and update the user docs".
4. [[DT-022-toolchain]], line 21: "the order override, project, `PATH`, pinned download". [[FR-010-choose-the-toolchain-in-a-fixed-order]] uses the project's toolchain only with `--trust-project`. Fix: add the condition.
5. [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] (a draft), line 31, uses the project's Kotlin version from the Kotlin plugin, with no `--trust-project` condition. That disagrees with FR-010 and [[CON-014-a-scan-runs-no-code-of-the-scanned-project]]. Also, [[CON-003-no-network-access-during-a-scan]] allows a download only of a pinned toolchain. Fix: decide whether the declared version needs `--trust-project`, and where its compiler comes from.
6. [[CC-009-fragment-format]] is `state: current` with `superseded-by: [[CC-002-extractor-contract]]`, but CC-002 (line 25) extends CC-009 and does not replace it. Fix: drop `superseded-by` and link the two pages through `related:`.
7. [[CON-010-extractors-pin-their-dependencies]] (line 20) and [[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]] (line 64) say that CI tests the oldest and the newest supported toolchain. Only Go runs a version matrix (`.github/workflows/check.yml:109`). Java 17, Node 22 and Dart 3.12.0 run one version each, although their ranges are 17+, 18+ and 3.11+. Fix: say what CI tests, or add the versions to CI.
8. [[QR-006-internal-refactors-do-not-change-the-output]], line 27: the measure covers "Java- and Kotlin-only scans …, ignoring `generated` and the new `analysis` field", which is the case of the jvm move. Rule 3 of the root `AGENTS.md` applies QR-006 to every refactor and ignores only `generated`. Fix: generalise the measure.

**Context / evidence.** Found by the inspect of 2026-12-11, with the code paths above. Items 5 and 7 need a decision. The others follow from the code or from the conventions.

**Options.**
1. Apply the proposed fixes in one Resolve run, and decide items 5 and 7 there — recommended: the fixes are small.
2. Split items 5 and 7 into their own Issues, and apply the rest now.

**Resolution.**
