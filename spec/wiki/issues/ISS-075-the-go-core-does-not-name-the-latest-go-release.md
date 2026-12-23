---
id: ISS-075
type: issue
title: The Go core does not name the latest Go release
status: open
created: 2026-12-23
updated: 2026-12-23
sources: []
related: ["[[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]"]
tags: [issue]
severity: minor
kind: contradiction
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# The Go core does not name the latest Go release

**What's unresolved.** `go.mod` is behind the latest Go release that its constraint asks for. Who updates it, and when?

**Affects.** [[CON-013-the-scanner-core-is-go-with-the-standard-library-only]], [[QR-011-the-go-core-passes-golangci-lint-with-complexity-at-most-10]].

**Context / evidence.**
- One side. [[CON-013-the-scanner-core-is-go-with-the-standard-library-only]] says "`go.mod` names the latest Go release, 1.27.4 on 2026-11-29". `internal/AGENTS.md` says the same.
- The other side. `go.mod` names 1.27.4 at commit `b8227a4`, and the CI job `go-versions (stable)` ran with Go 1.27.5 on 2026-12-23.
- No check compares the two, so the constraint breaks with each Go release until someone notices.

**Options.**
1. Update `go.mod` now, and change the constraint to "the latest Go release when a minor release of depviewer is tagged". (Recommended: the rule can then be kept, and each tag has a current Go.) The constraint is `accepted`, so the edit sets it back to `review`. `docs/quick-start.md` and `internal/AGENTS.md` name the version too.
2. Keep the constraint and let CI fail when `go.mod` is behind. A Go release then blocks unrelated pull requests.
3. Update `go.mod` now and keep the text. It goes stale with the next Go release.

**Resolution.** Open.
