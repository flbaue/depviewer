---
id: SRC-070
type: source
title: "Chat: Use the project's toolchain without asking for trust"
status: ingested
created: 2026-12-23
updated: 2026-12-23
tags: [source]
source-type: transcript
origin: "raw/ingested/2026-12-23-use-the-projects-toolchain.md"
captured: "2026-12-23"
sha256: 113caeaef205f2cf80b56af702a512fbf8f536adc9498e48ae286c9ab575d9f9
ingested-pages: ["[[FR-147-use-the-project-s-toolchain-on-every-scan]]", "[[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]", "[[FR-148-say-how-to-complete-a-scan]]", "[[FR-129-evaluate-change-coupling-and-hotspots-from-the-git-history]]", "[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[FR-145-report-the-gaps-of-a-scan-in-check]]", "[[RDM-020-m13-edit-mode]]", "[[FR-160-write-the-model-in-one-versioned-format]]", "[[CON-003-no-network-access-during-a-scan]]", "[[FR-010-choose-the-toolchain-in-a-fixed-order]]", "[[FR-011-record-the-provenance-of-every-language-and-module]]", "[[FR-109-load-go-modules-as-the-user-s-environment-says]]", "[[CC-001-the-model-as-the-contract-between-scanner-and-viewer]]", "[[CC-002-extractor-contract]]", "[[CC-003-persisted-view-keys]]"]
---

# Chat: Use the project's toolchain without asking for trust

The maintainer's decision to drop `--trust-project` and use the project's toolchain on every scan, and to tell users and agents how to complete a scan.

## Closing round
1. When do the pages about the flag change? → In the PR that builds FR-147, because the released binary still has the flag (recommended option).
2. May a scan change files of the project through Go's settings? → No. It always loads with `-mod=readonly` or `-mod=vendor` (recommended option).
3. Do the Git rule of FR-129 and the pinned Kotlin compiler of FR-052 stay without CON-014? → Yes, each with its own reason (recommended option).
4. Priority and release of FR-147? → Should, no release yet (recommended option). Answer 6 replaces the release.
5. Where does guidance on incomplete results appear? → In the terminal, the JSON of `check` and `query`, the viewer and the docs, as a requirement of its own with priority Should (recommended option).
6. Which release, asked after [[SRC-071-chat-edit-mode-and-a-read-only-viewer]] was captured? → [[RDM-020-m13-edit-mode]], ahead of [[FR-150-open-a-project-in-edit-mode]] (recommended option). [[FR-145-report-the-gaps-of-a-scan-in-check]] moves there too, because [[FR-148-say-how-to-complete-a-scan]] builds on it.
7. Does `check` fail by default when code was skipped ([[ISS-065-should-check-fail-by-default-when-the-scan-skipped-code]])? → Yes, with `--allow-incomplete` to opt out (recommended option). This replaces the opt-in of [[SRC-067-chat-gaps-in-a-scan]].
8. Does the model get one versioned format before more requirements extend it ([[ISS-066-the-model-has-no-format-version-and-no-explicit-keys]])? → Yes, as [[FR-160-write-the-model-in-one-versioned-format]] in the same release, before [[FR-145-report-the-gaps-of-a-scan-in-check]] (recommended option).

## Decisions in the opening round
- May a scan start the project's build itself? → Never. It just uses the project's toolchain (recommended option).
- What happens when an annotation processor crashes? → javac runs again without processors, and the result is marked incomplete (recommended option).
