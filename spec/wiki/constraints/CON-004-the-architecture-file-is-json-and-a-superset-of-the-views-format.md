---
id: CON-004
type: constraint
title: The architecture file is JSON and a superset of the views format
status: review
created: 2026-11-27
updated: 2027-01-01
sources: ["[[SRC-002-spec-architecture-file-and-rule-checks]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[ISS-002-does-the-json-reader-need-comment-support]]"]
tags: [constraint]
category: technical
---

# The architecture file is JSON and a superset of the views format

**Constraint.** The architecture file is JSON, read by the core's own reader. Every file exported by *Export views*, now in [[DT-032-edit-mode]], is a valid architecture file, and `--rules` and the import keep loading exports of older versions.

**Rationale / origin.** Follows from [[CON-013-the-scanner-core-is-go-with-the-standard-library-only]], as it did from [[CON-001-the-scanner-core-needs-only-a-jdk-17]] before: no YAML or custom DSL without a library. Existing exports must stay valid.

**Impact.** People edit JSON by hand, but comments are not supported: they would be lost on every save. Rules carry a `description` instead ([[ISS-002-does-the-json-reader-need-comment-support]]). Unknown fields are ignored and preserved ([[FR-026-read-the-architecture-file]]).
