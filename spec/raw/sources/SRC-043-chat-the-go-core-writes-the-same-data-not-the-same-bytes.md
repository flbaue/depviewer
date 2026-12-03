---
id: SRC-043
type: source
title: "Chat: the Go core writes the same data, not the same bytes"
status: ingested
created: 2026-12-02
updated: 2026-12-03
tags: [source]
source-type: transcript
origin: "raw/ingested/2026-12-02-go-core-same-data-not-same-bytes.md"
captured: "2026-12-02"
sha256: 3a67da73d7c69813488363e93d3b9b16b1454393560431cdff972654fd820023
ingested-pages: ["[[FR-071-ship-the-scanner-core-as-one-go-binary]]", "[[FR-072-scan-with-the-go-core]]", "[[FR-073-resolve-views-and-the-architecture-file-in-the-go-core]]", "[[FR-074-run-check-in-the-go-core]]", "[[BB-016-go-scanner-core]]", "[[DR-002-the-scanner-core-is-a-static-go-binary]]", "[[ISS-016-may-a-group-have-the-empty-id]]"]
---

# Chat: the Go core writes the same data, not the same bytes

The maintainer's answers during the review fixes of the FR-073 pull request: the Java null checks, ISS-016, and the parity rule changed from the same bytes to the same data and exit code, with the Go core's own behaviour on odd input, and the text report of `check` in FR-074.
