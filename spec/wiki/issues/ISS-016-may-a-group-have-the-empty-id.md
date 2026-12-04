---
id: ISS-016
type: issue
title: May a group have the empty id?
status: open
created: 2026-12-01
updated: 2026-12-02
sources: ["[[SRC-043-chat-the-go-core-writes-the-same-data-not-the-same-bytes]]"]
related: ["[[FR-026-read-the-architecture-file]]", "[[FR-028-decide-each-elements-group-by-precedence]]", "[[FR-073-resolve-views-and-the-architecture-file-in-the-go-core]]"]
tags: [issue]
severity: minor
kind: ambiguity
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: null
---

# May a group have the empty id?

**What's unresolved.** The architecture file accepts `""` as a group id, but `""` as a value in `assign` already means "explicitly ungrouped". The Java core treats a group with the id `""` as a real group. The Go core uses `""` internally for "no group", so it treats the elements of that group as ungrouped.

**Affects.** [[FR-026-read-the-architecture-file]], [[FR-028-decide-each-elements-group-by-precedence]], [[FR-073-resolve-views-and-the-architecture-file-in-the-go-core]].

**Context / evidence.** The fresh-session review of the FR-073 pull request (#33) found it on 2026-12-01. With `{"views": [{"id": "v", "groups": [{"id": "", "match": ["package:com.example.domain.**"]}, {"id": "g", "match": ["package:com.example.**"]}]}]}` on `test/fixture`, the Java core embeds `"P:fixture:com.example.domain": ""` in `matched` and the Go core embeds no entry. Layer order and `no-ungrouped` differ the same way. The maintainer chose to keep this difference in the FR-073 pull request and decide here.

**Options.**
1. Both cores reject `""` as a group id with a validation message. This changes [[FR-026-read-the-architecture-file]], and a file with such a group stops loading.
2. The Go core treats `""` as a real group, as the Java core does. Files keep loading, and `""` keeps two meanings in the format.

**Resolution.**
