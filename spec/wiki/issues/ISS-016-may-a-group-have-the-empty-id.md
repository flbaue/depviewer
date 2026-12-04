---
id: ISS-016
type: issue
title: May a group have the empty id?
status: resolved
created: 2026-12-01
updated: 2026-12-04
sources: ["[[SRC-043-chat-the-go-core-writes-the-same-data-not-the-same-bytes]]", "[[SRC-045-chat-decisions-on-the-plan-and-the-reviews-of-fr-074]]"]
related: ["[[FR-026-read-the-architecture-file]]", "[[FR-028-decide-each-elements-group-by-precedence]]", "[[FR-073-resolve-views-and-the-architecture-file-in-the-go-core]]", "[[FR-074-run-check-in-the-go-core]]"]
tags: [issue]
severity: minor
kind: ambiguity
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-04
---

# May a group have the empty id?

**What's unresolved.** The architecture file accepts `""` as a group id, but `""` as a value in `assign` already means "explicitly ungrouped". The Java core treats a group with the id `""` as a real group. The Go core uses `""` internally for "no group", so it treats the elements of that group as ungrouped.

**Affects.** [[FR-026-read-the-architecture-file]], [[FR-028-decide-each-elements-group-by-precedence]], [[FR-073-resolve-views-and-the-architecture-file-in-the-go-core]], [[FR-074-run-check-in-the-go-core]] (the empty id decided check's exit code: `forbid` to `""` exited 1 in the Java core and 0 in the Go core).

**Context / evidence.** The fresh-session review of the FR-073 pull request (#33) found it on 2026-12-01. With `{"views": [{"id": "v", "groups": [{"id": "", "match": ["package:com.example.domain.**"]}, {"id": "g", "match": ["package:com.example.**"]}]}]}` on `test/fixture`, the Java core embeds `"P:fixture:com.example.domain": ""` in `matched` and the Go core embeds no entry. Layer order and `no-ungrouped` differ the same way. The maintainer chose to keep this difference in the FR-073 pull request and decide here.

**Options.**
1. Both cores reject `""` as a group id with a validation message. This changes [[FR-026-read-the-architecture-file]], and a file with such a group stops loading.
2. The Go core treats `""` as a real group, as the Java core does. Files keep loading, and `""` keeps two meanings in the format.

**Resolution.** Option 1, decided by the maintainer on 2026-12-04: both cores reject a group with the id `""`, exit 2. Applied in [[FR-026-read-the-architecture-file]].
