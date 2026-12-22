---
id: DN-008
type: deployment-node
title: Go process
status: draft
created: 2026-12-09
updated: 2026-12-22
sources: ["[[SRC-056-chat-go-support]]"]
related: []
tags: [deployment-node]
stereotype: container
parent: "[[DN-001-developer-machine]]"
hosts: ["[[BB-017-go-extractor]]"]
connects:
  - {to: "[[EIF-006-package-registries]]", protocol: HTTPS, note: "modules and toolchains, only with --trust-project"}
technology: "Go (lower bound only), vendored golang.org/x/tools"
drivers: []
decisions: []
state: current
superseded-by:
---

# Go process

> follows [[arc42]] (section 7)

## Purpose

Runs the Go extractor, one process per scan and chosen `go`.
