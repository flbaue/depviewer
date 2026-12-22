---
id: FR-085
type: functional-requirement
title: "Propose a draft architecture file"
status: review
created: 2026-12-06
updated: 2026-12-22
sources: ["[[SRC-050-chat-strategic-product-review]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-084-start-and-maintain-the-architecture-file-easily]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 1
goal: []
delivery: implemented
delivery-checked: "2026-12-22T04:11:51Z"
---

# Propose a draft architecture file

## Rationale

An empty file is the hardest start. The levelization already shows an order the code follows.

## Requirement

`depviewer init [--force] [<project-dir>]` scans one project folder, by default the current one, and writes a draft `architecture.json` into it, whole or not at all. It takes the scan options `--cp`, `--classes`, `--trust-project`, `--no-tests` and `--exclude`.

The draft holds one view:

- **Groups:** one per module when there are several, else one per package one level below the longest package prefix all code shares. Files directly in the prefix stay ungrouped, and `init` says so. Test code and externals get no group.
- **Order:** levelized as in the viewer ([[FR-015-levelize-and-sort-siblings]]), without test code and externals, ties by name. Files directly in the prefix count for the order, too. Groups in one cycle share a layer: each is a subgroup of one group, which stands in the order.
- **Rules:** `layers` over that order and `no-cycles` at level `package`. The fresh draft does not violate its `layers` rule.

An existing file is never overwritten without `--force`. With `--force`, only its `exclude` list is kept ([[FR-116-exclude-folders-from-a-scan]]). If that list cannot be read, or the file is a link that leads nowhere, `init` refuses. The globs of `--exclude` are added to that list, so that `check` leaves out the same code.

`init` exits 0 when it wrote the file, 1 when the scan failed or found no code outside tests or the file cannot be written, and 2 on invalid arguments or an existing file it may not replace. It writes nothing on 1 and 2.

## Acceptance criteria

- [ ] On the fixture, `init` writes groups for the packages below `com.example`, and `check` reads the file without exit code 2.
- [ ] On the fixture, `domain` and `service`, which depend on each other, share a layer, and `check` finds no violation of `layers`.
- [ ] On the Maven fixture and the TypeScript monorepo, `init` writes one group per module.
- [ ] With an existing `architecture.json`, `init` exits 2 and leaves the file byte-identical. With `--force` it replaces the file and keeps its `exclude` list, and refuses when it cannot read that list.
- [ ] When a package depends on another one through a file directly in the prefix, it stands above it in the order.
- [ ] On a folder without sources, `init` exits 1 and writes nothing.

## Hierarchy

- **Parent:** [[FR-084-start-and-maintain-the-architecture-file-easily]]
- **Children:** none.
