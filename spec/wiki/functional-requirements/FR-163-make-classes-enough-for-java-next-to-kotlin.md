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

**One option.** With `--classes`, `javac` also gets the compiled classes in the folders that [[FR-070-read-dependencies-from-compiled-classes]] reads, of every scanned module. Nobody has to name the project's own class folders with `--cp`. `--cp` stays for libraries. The Java code of a module is compiled against the classes of its own module when another module or source set has a class with the same name ([[FR-099-keep-classes-with-the-same-name-in-different-modules]], [[FR-131-keep-classes-with-the-same-name-in-different-source-sets]]). Two Kotlin classes with the same name in different modules still share one node until [[FR-052-analyse-kotlin-with-the-kotlin-compiler]].

**Old classes.** With `--classes`, `javac` does not get a class from the project's own class folders when its source file is newer than the class or no longer exists. The source file can also lie in a folder for generated code, such as `target/generated-sources`, or be excluded from the scan, so generated code keeps working. This also holds for own class folders that `--cp` or a module's `target/classpath.txt` names ([[SRC-073-chat-one-option-for-compiled-classes|closing round, answers 3, 4 and 6]]). Java references to a Kotlin class that is left out are matched by name. The scan reports `java-kotlin-references` where Java uses Kotlin code that changed after the build, and advises to build again. Without `--classes`, the classpath is used as it is.

**A note when the option is missing.** When the classpath holds classes of the project that come from its Kotlin files and `--classes` is not set, the scan prints a note that some links can be missing, and suggests `--classes`. The reports of `check` and `query` name it as a known limit, also with `--model`, so the model records it. It is no gap and never changes an exit code. It does not appear for library jars and for classes that come from Java files.

**Annotation processors.** The class folders that `--classes` adds are not searched for annotation processors, so the option never starts more code of the project. Folders that `--cp` or `target/classpath.txt` names are searched as today ([[FR-147-use-the-project-s-toolchain-on-every-scan]], [[SRC-073-chat-one-option-for-compiled-classes|closing round, answer 5]]).

**MCP.** Every tool with the option `classpath` gets the option `classes`, which passes `--classes` on ([[FR-047-serve-scan-query-and-check-over-mcp]]).

The scan runs no build ([[CON-015-a-scan-uses-the-project-s-toolchain-but-never-runs-its-build]]).

The delivery updates the pages and docs that describe today's behaviour:

- [[FR-148-say-how-to-complete-a-scan]]: the advice for `java-kotlin-references`.
- [[FR-145-report-the-gaps-of-a-scan-in-check]]: a known limit is something the extractor never records. The new one depends on the options of the scan.
- [[FR-070-read-dependencies-from-compiled-classes]], [[FR-008-resolve-library-types-from-the-classpath]], [[FR-047-serve-scan-query-and-check-over-mcp]] and the user docs.

## Acceptance criteria

In the first two, all libraries are on the classpath, also the Kotlin standard library where Java needs it.

- [ ] A built project with two modules, each with Java next to Kotlin, gives no Java errors with `--classes` alone, and the calls that are lost without a build are recorded in both modules.
- [ ] That scan has the same dependencies as one with `--classes --cp` and both class folders.
- [ ] After a change to a Kotlin file that Java code uses, without a new build, a scan with `--classes` reports `java-kotlin-references` for that module and suggests to build again. The same happens when `--cp` or `target/classpath.txt` names the class folder too.
- [ ] After such a Kotlin file is deleted without a new build, a scan with `--classes` reports an error for the Java code that uses it, also when `--cp` or `target/classpath.txt` names the class folder.
- [ ] After a build, Java code that uses a class generated into `target/generated-sources` or `build/generated` gives no error with `--classes`, also when `--cp` names the class folder.
- [ ] Without `--classes`, but with the folder of the project's compiled Kotlin classes on `--cp` or in `target/classpath.txt`, the scan prints a note that suggests `--classes`, and the reports of `check` and `query` name the limit, also with `--model`. The exit code is the same as without the note, also with `--require-complete`.
- [ ] No such note appears for a project with only Java, for library jars, and for a mixed project where the classpath names only the folder of its Java classes, such as `build/classes/java/main`.
- [ ] When two modules have a Kotlin class with the same qualified name and different members, the Java code of each module gives no errors with `--classes`.
- [ ] An annotation processor in the project's own compiled classes does not run with `--classes` alone, and runs as today when `--cp` names its folder.
- [ ] Each MCP tool with `classpath` accepts `classes`, and the MCP `check` with it returns the same report as `check --classes --format json`.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.

> [!note] Open points
> The approach is not tested yet. A short test comes before the plan, above all for classes with the same name in several modules and for the time a scan takes.
>
> - An old jar of another module, such as one in `~/.m2` that `target/classpath.txt` names, counts as a library. A scan with it can still use old types.
> - Classes that a tool writes without any source file on disk are left out too, so references to them can show errors.
> - The agent suggests that `docs/agents.md` also says how to scan once on the command line and to pass the result to the MCP tools as `model`.
> - File times decide whether a class is old. After a fresh checkout with a cached build, all sources can look newer, and the scan then asks for a build.
> - [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] is to give `javac` the Kotlin types without a build. The option then stays useful for what [[FR-070-read-dependencies-from-compiled-classes]] covers.
> - More users will use `--classes`, so [[ISS-099-a-corrupt-class-file-may-stop-a-scan-with-classes]] matters more.
