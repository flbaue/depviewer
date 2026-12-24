---
id: FR-163
type: functional-requirement
title: Make --classes enough for Java next to Kotlin
status: draft
created: 2026-12-24
updated: 2026-12-24
sources: ["[[SRC-073-chat-one-option-for-compiled-classes]]"]
related: ["[[FR-070-read-dependencies-from-compiled-classes]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-011-jvm-extractor]]", "[[BB-016-go-scanner-core]]", "[[BB-015-mcp-server]]"]
priority: Should
lane: backbone
order:
goal: []
delivery:
delivery-checked:
---

# Make --classes enough for Java next to Kotlin

## Rationale

`javac` does not see a project's Kotlin code, so a scan loses some references of the Java code next to it. After a build, a complete scan needs `--classes` and also `--cp` with the class folder of every module ([[FR-148-say-how-to-complete-a-scan]]). With only `--classes` the errors stay. With only `--cp` the errors are gone, but links to some Kotlin methods and constructors are missing and nothing says so. The MCP tools have no option for `--classes` at all.

## Requirement

**One option.** With `--classes`, `javac` also gets the compiled classes that [[FR-070-read-dependencies-from-compiled-classes]] reads, of every scanned module. Nobody has to name the project's own class folders with `--cp`. `--cp` stays for libraries. A class with the same name in several modules stays the class of its own module ([[FR-099-keep-classes-with-the-same-name-in-different-modules]]).

**Old classes.** `javac` does not get a class that is older than its source file. Java references to that file are then matched by name, and the scan reports `java-kotlin-references` with the advice to build again. This also holds for the project's own class folders that `--cp` or a module's `target/classpath.txt` names ([[SRC-073-chat-one-option-for-compiled-classes|closing round, answer 3]]). A scan with `--classes` therefore never looks complete because of an old build.

**A note when the option is missing.** When the classpath holds classes of the project that come from its Kotlin files and `--classes` is not set, the scan prints a note that some links can be missing, and suggests `--classes`. The reports of `check` and `query` name it as a known limit. It is no gap, so it never changes an exit code. It does not appear for library jars and for classes that come from Java files.

**MCP.** Every tool with the option `classpath` gets the option `classes`, which passes `--classes` on ([[FR-047-serve-scan-query-and-check-over-mcp]]).

**Limits.** The project's own class folders are not searched for annotation processors, because the build does not run them on their own module either ([[FR-147-use-the-project-s-toolchain-on-every-scan]]). The scan runs no build ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]).

The delivery updates the pages and docs that describe two options today: the advice for `java-kotlin-references` in [[FR-148-say-how-to-complete-a-scan]], [[FR-070-read-dependencies-from-compiled-classes]], [[FR-008-resolve-library-types-from-the-classpath]] and the user docs. `docs/agents.md` also says how to scan once on the command line and to pass the result to the MCP tools as `model`.

## Acceptance criteria

- [ ] A built project with two modules, each with Java next to Kotlin, gives no Java errors with `--classes` alone, and the calls that are lost without a build are recorded in both modules.
- [ ] That scan has the same dependencies as one with `--classes --cp` and both class folders.
- [ ] After a change to a Kotlin file without a new build, a scan with `--classes` reports `java-kotlin-references` for the module, also when `--cp` or `target/classpath.txt` names the class folder.
- [ ] With only `--cp` and the folder of the project's compiled Kotlin classes, the scan prints a note that suggests `--classes`, the reports of `check` and `query` name the limit, and the exit code is the same as without the note, also with `--require-complete`.
- [ ] A project with only Java and a project with only library jars on `--cp` get no such note.
- [ ] A Kotlin class with the same qualified name in two modules stays two nodes, and the Java code of each module links to its own.
- [ ] An annotation processor in the project's own compiled classes does not run because of `--classes`.
- [ ] Each MCP tool with `classpath` accepts `classes`, and the MCP `check` with it returns the same report as `check --classes --format json`.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.

> [!note] Open points
> The approach is not tested yet. A short test comes before the plan, above all for classes with the same name in several modules and for the time a scan takes.
>
> - File times decide whether a class is old. After a fresh checkout with a cached build, all sources can look newer, and the scan then asks for a build.
> - [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] is to give `javac` the Kotlin types without a build. The option then stays useful for what [[FR-070-read-dependencies-from-compiled-classes]] covers.
> - More users will use `--classes`, so [[ISS-099-a-corrupt-class-file-may-stop-a-scan-with-classes]] matters more.
