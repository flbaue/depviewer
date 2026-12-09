---
id: DN-008
type: deployment-node
title: Go process
status: draft
created: 2026-12-09
updated: 2026-12-09
sources: ["[[SRC-055-chat-go-support]]"]
related: []
tags: [deployment-node]
stereotype: container
parent: "[[DN-001-developer-machine]]"
hosts: ["[[BB-017-go-extractor]]"]
connects: []
technology: "Go (the last two releases), vendored golang.org/x/tools"
drivers: []
decisions: []
state: planned
superseded-by:
---

# Go process

> follows [[arc42]] (section 7)

## Purpose

Runs the Go extractor, one process per scan and chosen `go`.
