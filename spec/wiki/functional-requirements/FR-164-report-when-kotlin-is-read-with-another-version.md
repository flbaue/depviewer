---
id: FR-164
type: functional-requirement
title: Report when Kotlin is read with another version
status: draft
created: 2026-12-25
updated: 2026-12-25
sources: ["[[SRC-074-chat-report-when-kotlin-is-read-with-another-version]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]", "[[BB-011-jvm-extractor]]"]
priority: Should
lane: backbone
order:
goal: []
delivery:
delivery-checked:
---

# Report when Kotlin is read with another version

## Rationale

Another Kotlin version than the project's can resolve the same code to other declarations. Which compiler [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] finds can depend on the machine: without the project's own in the cache of its build, it is the `kotlinc` on the `PATH`. The scan prints the version it uses, but nobody who reads only a report learns that it is not the declared one ([[SRC-074-chat-report-when-kotlin-is-read-with-another-version]]).

## Requirement

The reports say when the Kotlin code of a module was read with another minor version than the module declares, such as 2.4 instead of 2.2. A difference only in the patch version, such as 2.2.0 and 2.2.21, is not reported.

- **What it says:** the declared version, the version used with its source ([[FR-011-record-the-provenance-of-every-language-and-module]]), the modules, and how to get the declared one: build the project once, or set `DEPVIEWER_KOTLIN`. For a declared version outside the supported range it names the range instead, because depviewer cannot read the code with that version.
- **Several modules:** one compiler reads all of them. Each declared version that differs is one entry with its modules. Modules that declare the version used are not listed.
- **An override** is listed like any other choice, and named as the source.
- **Unknown version:** when depviewer can read no declared version for a module, the entry says so and names the version used. This is the case when a Gradle convention plugin or a parent POM outside the project sets it.
- **Where:** the output of the scan, the text, JSON and SARIF reports of `check` and the reports of `query`, next to the gaps of [[FR-145-report-the-gaps-of-a-scan-in-check]], so MCP has it too. The model carries it, so `check --model` reports the same.
- **Viewer:** the tooltip of Kotlin in the header says it. The language gets no incomplete mark, because all of its code was read.
- **Exit code:** it never changes, also not with `--require-complete`.

Kotlin code that was skipped has no such entry, because no version read it.

## Acceptance criteria

- [ ] A project that declares Kotlin 2.2.21 and is read with a `kotlinc` 2.4.0 from the `PATH` has an entry with both versions, the source and the module in the text, JSON and SARIF reports of `check`. The scan prints it too.
- [ ] `check --require-complete` on that project exits 0 when no rule is broken.
- [ ] A project that declares 2.2.0 and is read with 2.2.21 has no entry.
- [ ] The same project as in the first criterion, read with 2.4.0 from `DEPVIEWER_KOTLIN`, has the entry with the override as the source.
- [ ] In a project whose module `app` declares 2.4.0 and whose module `legacy` declares 2.2.21, read with 2.4.0, the entry names `legacy` and not `app`.
- [ ] A project whose build files name no Kotlin version has an entry that says the declared version is unknown and names the one used.
- [ ] A project on Kotlin 2.1 that is read with 2.4.0 has an entry that names the supported range.
- [ ] `check --model` on a model of the first project gives the same entry, and so do a `query` with `--format json` and the MCP tool `check`.
- [ ] The viewer's tooltip of Kotlin names both versions, and the header shows no incomplete mark.
- [ ] A project without Kotlin, and one whose Kotlin code was skipped, has no entry.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
