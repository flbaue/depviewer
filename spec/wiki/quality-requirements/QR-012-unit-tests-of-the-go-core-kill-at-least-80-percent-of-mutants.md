---
id: QR-012
type: quality-requirement
title: Unit tests of the Go core kill at least 80 % of mutants
status: accepted
created: 2026-11-28
updated: 2026-12-22
sources: ["[[SRC-037-chat-the-go-core-rewrite-with-linting-and-mutation-testing]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-040-chat-decisions-on-the-fourth-review-of-the-go-core-capture]]", "[[SRC-053-chat-ci-runs-what-a-change-can-affect]]", "[[SRC-004-guide-for-ai-coding-agents]]"]
related: ["[[QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10]]", "[[CC-005-spec-first-then-test-driven]]", "[[ISS-062-the-mutation-tests-never-fail-below-their-thresholds]]"]
tags: [quality-requirement]
dimensions: [maintainable, reliable]
priority: should
testable: true
---

# Unit tests of the Go core kill at least 80 % of mutants

**Q42 dimensions.** Maintainable, reliable.

The unit tests of the Go core fail when its logic changes, not only when it stops compiling.

**Scenario (Q42 quality scenario).**  <!-- follows [[Q42]], https://quality.arc42.org -->
- **Source.** A [[STK-005-contributors|contributor]] or an [[STK-003-ai-coding-agents|AI coding agent]].
- **Stimulus.** Opens a PR that changes the Go module or its lint or mutation settings.
- **Environment.** CI, in a job separate from `scripts/check.sh`. Locally with `scripts/mutation.sh`.
- **Response.** gremlins, at an exact version pinned in the CI workflow and `scripts/mutation.sh` and never in the core's `go.mod`, mutates the Go core and runs its unit tests (`go test`, standard library `testing` only, no assertion library) against each mutant. `scripts/check.sh` and CI also run `go test ./...` once.
- **Measure.** Test efficacy (killed ÷ (killed + lived)) is at least 80 % and mutant coverage (mutants in code the tests run ÷ all mutants) is at least 80 %, or the job fails (set in `.gremlins.yaml`, as gremlins 0.6.0 ignores both limits on the command line).

**Applies to.** [[FR-071-ship-the-scanner-core-as-one-go-binary]], from the first commit of Go code, the module without build tags, `extractors/` and `test/`. Only the embed declaration of [[FR-076-build-release-binaries-for-six-platforms]] is behind a tag.
**Tensions.** gremlins is third-party tooling ([[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]). A score target invites tests written for the score. The end-to-end checks and the parity check of [[FR-071-ship-the-scanner-core-as-one-go-binary]] stay the second net. The jvm extractor, the TypeScript, Dart and Go extractors and the viewer are not covered yet.
