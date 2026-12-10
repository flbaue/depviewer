# The jvm extractor

This file is for AI agents and extends the [AGENTS.md](../AGENTS.md) at the root, whose workflow,
rules and invariants still apply. Paths in code spans are relative to the repository root unless a list names the files of one folder; links are relative to this file.

The jvm extractor ([BB-011](../spec/wiki/building-blocks/BB-011-jvm-extractor.md)), Java 17, JDK only, package `depviewer`: a separate process the core starts like the other extractors. `JvmExtractor` speaks the extractor contract (`--describe`, the request, the fragment), runs `JavaScanner` = javac Trees API (parses *and attributes*, exact; `JavaGroups` compiles one javac run per module when two modules declare a class with the same name, [FR-099](../spec/wiki/functional-requirements/FR-099-keep-classes-with-the-same-name-in-different-modules.md)) and `KotlinScanner` (on `KotlinDeclarations` and `KotlinTokens`) = built-in lexer/parser, name-based resolution ([FR-004](../spec/wiki/functional-requirements/FR-004-analyse-kotlin-by-name.md)), and prints its model as a fragment in the model's own order; `ClassFiles` reads class files and `ClassMode` links what they use to the model with `--classes` ([FR-070](../spec/wiki/functional-requirements/FR-070-read-dependencies-from-compiled-classes.md)); `Classpath` builds the classpath from the request, `target/classpath.txt` and the jars in `target/dependency`, `lib` and `libs` ([FR-106](../spec/wiki/functional-requirements/FR-106-read-what-an-existing-build-wrote.md)); `Root` is a source root of the request and `Failed` a run that cannot go on; `src/architecture.json` holds its layers (entry point, scanners, scanner support, model) and forbids cycles, and `./depviewer check src` checks them; `Model` = the nodes, edges, packages and externals the two scanners build; `Json` = minimal JSON reader and writer. The `depviewer` wrapper compiles it into `build/depviewer-classes`; a release build embeds it as `build/depviewer.jar`.

## Conventions

- jvm extractor: Java 17 language level, standard library only (`src/depviewer/`). Keep
  `javac -Xlint:all` warning-free.
