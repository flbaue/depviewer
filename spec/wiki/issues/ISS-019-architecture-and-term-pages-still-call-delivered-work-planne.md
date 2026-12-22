---
id: ISS-019
type: issue
title: Architecture and term pages still call delivered work planned
status: resolved
created: 2026-12-11
updated: 2026-12-22
sources: []
related: ["[[SOL-002-each-language-is-analysed-by-its-own-toolchain]]", "[[SOL-003-zero-setup-and-small-enough-to-inspect]]", "[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[DT-005-module]]", "[[DT-019-extractor]]", "[[CON-007-checking-a-saved-model-needs-no-language-toolchain]]", "[[CC-001-the-model-as-the-contract-between-scanner-and-viewer]]", "[[BB-006-toolchain-runner]]", "[[QR-007-names-from-scanned-code-cannot-inject-markup]]"]
tags: [issue]
severity: minor
kind: gap
category: architecture
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-22
---

# Architecture and term pages still call delivered work planned

**What's unresolved.** These pages describe work that has since been delivered as planned, or name parts that are gone. None of them is a functional requirement, so fixing them sets off no drift check.

**Affects.**
- [[SOL-002-each-language-is-analysed-by-its-own-toolchain]], line 28: "Today Java and Kotlin still run inside the core … The migration to the `jvm` extractor ([[BB-011-jvm-extractor]]) is planned." [[BB-007-java-scanner]] and [[BB-008-kotlin-scanner]] are children of BB-011, and all three are `state: current`. The page is `state: target`, although everything it describes is built.
- [[SOL-003-zero-setup-and-small-enough-to-inspect]]: line 24 says [[BB-001-depviewer-wrapper-script]] compiles the jvm extractor in a clone, but [[FR-108-build-depviewer-from-a-clone-like-a-release]] deleted that script. Line 26 says "once [[FR-105-run-the-projects-build-only-when-trusted]] is built".
- [[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]], line 52: "once FR-105 is built".
- [[DT-005-module]], line 19: "`go.mod` once [[FR-110-find-go-modules-packages-and-files]] is built".
- [[DT-019-extractor]], line 23: "analyses no language itself once DR-001 is done".
- [[CON-007-checking-a-saved-model-needs-no-language-toolchain]], line 16: "nothing but the depviewer binary once the Go core … is delivered". [[FR-075-replace-the-java-core-with-the-binary]] is delivered.
- [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]], line 40: "Planned additions: `analysis` …, resolved assignments and violations". `analysis` is in the model (`internal/model/model.go:177`). Assignments and violations are embedded per view in the views JSON, not in the model (`internal/arch/embed.go:9-58`).
- [[BB-006-toolchain-runner]], line 26: this outdated block of the Java core names Go ([[BB-017-go-extractor]]), but Go came after the Java core was deleted.
- [[QR-007-names-from-scanned-code-cannot-inject-markup]], line 33: "No automated check with such a name exists yet." `internal/cli/html_test.go:106-111` tests the view name `</script><img src=x>`, and `internal/jsonv/jsonv_test.go:129` tests the escaping of `<`, `>` and `&`. Only the viewer's `esc()` has no test.

**Context / evidence.** Found by the inspect of 2026-12-11. The line numbers refer to `main` at 89ddc28.

**Options.**
1. Rewrite each statement to describe what is delivered, in one Resolve run — recommended: it is wording only, and the code paths above give the facts.
2. Fix only the `current` pages and leave the outdated BB-006 as it is — the anachronism stays.

**Resolution.** On 2026-12-22 the maintainer chose option 1. All nine pages now describe the shipped behaviour or, for BB-006, the languages the Java runner supported before its removal. QR-007 distinguishes the automated checks from the remaining viewer test gap.
