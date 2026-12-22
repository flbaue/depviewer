---
id: CON-007
type: constraint
title: Checking a saved model needs no language toolchain
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]"]
related: ["[[ISS-019-architecture-and-term-pages-still-call-delivered-work-planne]]"]
tags: [constraint]
category: technical
---

# Checking a saved model needs no language toolchain

**Constraint.** `depviewer check --model deps.json --rules architecture.json` checks a saved scan against the supplied rules using only the depviewer binary ([[DR-002-the-scanner-core-is-a-static-go-binary]]).

**Rationale / origin.** CI and agents can check against a model produced elsewhere, without installing Node or Dart.

**Impact.** The model must carry everything rules need, including provenance ([[FR-011-record-the-provenance-of-every-language-and-module]]).
