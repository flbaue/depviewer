---
id: FR-164
type: functional-requirement
title: Report when Kotlin is read with another version
status: draft
created: 2026-12-25
updated: 2027-01-01
sources: ["[[SRC-074-chat-report-when-kotlin-is-read-with-another-version]]", "[[SRC-075-chat-show-the-kotlin-versions-without-a-mouse]]", "[[SRC-078-chat-the-built-steps-of-m13-to-revisit]]"]
related: ["[[FR-052-analyse-kotlin-with-the-kotlin-compiler]]", "[[ISS-193-kotlin-compiler-version-range-regex-inconsistent-with-build]]", "[[ISS-216-five-delivered-requirements-marked-outdated-by-related-only]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]", "[[BB-011-jvm-extractor]]"]
priority: Should
lane: backbone
order:
goal: []
delivery: implemented
delivery-checked: "2027-01-01T17:28:33+00:00"
---

# Report when Kotlin is read with another version

## Rationale

Another Kotlin version than the project's can resolve the same code to other declarations. Which compiler [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] finds can depend on the machine: without the project's own in the cache of its build, it is the `kotlinc` on the `PATH`. The scan prints the version it uses, but nobody who reads only a report learns that it is not the declared one ([[SRC-074-chat-report-when-kotlin-is-read-with-another-version]]).

## Requirement

The reports say when the Kotlin code of a module was read with another minor version than the module declares, such as 2.4 instead of 2.2. A difference only in the patch version, such as 2.2.0 and 2.2.21, is not reported.

- **What it says:** the declared version, the version used, its source ([[FR-011-record-the-provenance-of-every-language-and-module]]) and the modules.
- **What to try** depends on the module, and the first case that applies counts:
  - The declared version is outside the supported range: nothing. The entry names the range.
  - The declared version is unknown: set `DEPVIEWER_KOTLIN` to the project's version. With an override nothing, and the entry says that depviewer cannot compare the versions.
  - Another module declares a newer supported minor version: nothing. The entry says that one compiler reads all modules.
  - An override chose the compiler: unset or change `DEPVIEWER_KOTLIN`.
  - Otherwise: build the project once.
- **Several declarations** for one module, such as 2.2 in its own build file and 2.4 in the root or `buildSrc`: the nearest one to the module's folder counts.
- **The scan chooses by the same rule.** Of the nearest declarations of all modules, the newest supported one reads the code. This changed [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].
- **Several modules:** one compiler reads all of them. Each declared version that differs is one entry with its modules. Modules that declare the version used are not listed.
- **An override** is listed like any other choice, and named as the source.
- **Unknown version:** when depviewer can read no declared version for a module, the entry says so and names the version used. This is the case when a Gradle convention plugin or a parent POM outside the project sets it, or when there is no build file at all.
- **Where:** the output of the scan, the text, JSON and SARIF reports of `check` and the JSON of `query`, so MCP has it too. In JSON it is a list of its own in `gaps` ([[FR-145-report-the-gaps-of-a-scan-in-check]]), and `format` stays 1. It is no cause of an incomplete scan ([[FR-148-say-how-to-complete-a-scan]]).
- **Model:** it carries the declared versions, so `check --model` reports the same. For a model of v0.6 or earlier, which has none, the list is `null` in JSON, and the text report says nothing.
- **Viewer:** the tooltip of Kotlin in the header says it, and so does the section Scan of the overview, as text, so that it can be read without a mouse ([[SRC-075-chat-show-the-kotlin-versions-without-a-mouse]]). The language gets no incomplete mark, because all of its code was read. In the overview it stands under a heading of its own and not among the causes of an incomplete scan, because it is none ([[SRC-078-chat-the-built-steps-of-m13-to-revisit]]).
- **Exit code:** it never changes, also not with `--require-complete`.

Kotlin code that was skipped has no such entry, because no version read it.

## Acceptance criteria

- [ ] A project that declares Kotlin 2.2.21 and is read with a `kotlinc` 2.4.0 from the `PATH` has an entry with both versions, the source and the module in the text, JSON and SARIF reports of `check`. The scan prints it too.
- [ ] `check --require-complete` on that project exits 0 when no rule is broken.
- [ ] A project that declares 2.2.0 and is read with 2.2.21 has no entry.
- [ ] The same project as in the first criterion, read with 2.4.0 from `DEPVIEWER_KOTLIN`, has the entry with the override as the source.
- [ ] In a project whose module `app` declares 2.4.0 and whose module `legacy` declares 2.2.21, read with 2.4.0, the entry names `legacy` and not `app`.
- [ ] In a project whose root declares 2.4.0 and whose module declares 2.2.21, the module's declared version is 2.2.21. With both compilers in the cache, 2.2.21 reads it, and there is no entry.
- [ ] A project whose build files name no Kotlin version, and a folder of Kotlin files without any build file, each have an entry that says the declared version is unknown and names the one used.
- [ ] A project on Kotlin 2.1 that is read with 2.4.0 has an entry that names the supported range.
- [ ] `check --model` on a model of the first project gives the same entry, and so do a `query` with `--format json` and the MCP tool `check`.
- [ ] Each case under "What to try" gives its own advice, and an override never gets the advice to build.
- [ ] With an override, a module on Kotlin 2.1 gets the supported range, and one with an unknown version gets no advice.
- [ ] When `app` declares 2.4.0 and `legacy` 2.2.21, and only 2.2.21 is in the cache, the entry of `app` advises to build. When neither is and the `PATH` has 2.5, `app` gets that advice and `legacy` gets none.
- [ ] For a model of v0.6, the JSON of `check --model` has `null`, and the text report does not mention it.
- [ ] The viewer's tooltip of Kotlin names both versions, and the header shows no incomplete mark.
- [ ] The section Scan of the overview names the declared version, the version used, the modules and what to try as visible text, and nothing when no version differs.
- [ ] A project without Kotlin, and one whose Kotlin code was skipped, has no entry.
- [ ] In a project with both a cause of an incomplete scan and such an entry, the overview shows them under two headings.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
