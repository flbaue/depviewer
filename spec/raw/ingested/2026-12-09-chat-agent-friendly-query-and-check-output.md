# Query and check output an agent can read at a glance

Source: chat between the maintainer and Claude Code on 2026-12-09. Claude Code had used depviewer
to check depviewer's own jvm extractor (`src/`), the TypeScript and the Dart extractor, found a
cycle, moved `Root`, `Failed` and the classpath out of `JvmExtractor` and wrote
`src/architecture.json` for the extractor's layers.

The maintainer asked: "how the depviewer worked for you as an agent?"

The agent named what worked (edges with file and line in `query cycles`, `check` and `describe` on
an architecture file, `--model` to answer without rescanning) and seven places where it had to work
around depviewer. The maintainer asked for a raw note on three of them: "write a raw note for items
2, 3 and 7".

## 1. Dependencies between files or types as one line per pair

The agent's first question on an unknown code base was: which file uses which, and how often? No
command answered it. `query dependencies <selector>` lists the elements one selection depends on,
member by member. The agent wrote a Python script against the model that rolled every edge up to
its source and target file and counted them:

```
src: ClassMode.java -> ClassFiles.java (55)
src: ClassMode.java -> JvmExtractor.java (4)
src: KotlinDeclarations.java -> KotlinTokens.java (217)
src: KotlinTokens.java -> JvmExtractor.java (2)
```

Those few lines showed the problem at once: small counts that point up to the entry point. The
agent then needed a second script to see which targets the small counts were
(`JvmExtractor.Root`, `JvmExtractor.Failed`, `buildClasspath`).

What the agent wished for: an answer at `--level file` or `--level type` with one line per pair of
elements and the number of references, for a whole module or selection, for example
`query dependencies module:src --level file --summary`. Optionally the targets inside the target
element, so that "4 references to `JvmExtractor.java`, all to `JvmExtractor.Root`" is one line.

## 2. Cycles short enough to read

`query cycles --level file` on the extractor printed one cycle of seven files and then more than
40 lines, one per member-level edge, for example:

```
depviewer.JavaGroups.groups(List<CompilationUnitTree>, Map<Path,Root>, Map<String,List<String>>) -> depviewer.JvmExtractor.Root  uses  depviewer/JavaGroups.java:119
```

The cause was simple: five files used the nested type `JvmExtractor.Root`. To see that, the agent
wrote a script that grouped the edges of the cycle by source and target file and listed the
distinct targets:

```
ClassMode.java -> JvmExtractor.java : JvmExtractor.Root, Root.module, Root.projectDir
JavaGroups.java -> JvmExtractor.java : JvmExtractor.Root, Root.module
```

What the agent wished for: a short form of the cycle answer, with the cycle's members and, per
pair of members, the number of references and the elements they reach, the full edge list only on
request. The JSON answer may keep every edge.

## 3. A summary of `check` by rule

`check --rules src/architecture.json` on the code before the fix printed 51 KB: 27 errors, each
with all its edges. The agent counted them with `grep`, `sort` and `uniq` to get the first screen it
needed:

```
14  layering        scanners -> entry
11  layering        support -> entry
 1  no-file-cycles  (7 files)
 1  no-type-cycles  JavaScanner, JvmExtractor
```

What the agent wished for: a summary that counts the violations by rule and pair of groups, before
the details or instead of them, for example with an option on `check`. The last line of `check`
already counts errors and warnings, but not by rule or by groups.

## Not asked for here

The other four places the agent named stay out of this note: Go cannot be scanned yet (FR-053),
`query cycles` stops at the type level, choosing folders to leave the test fixtures out of a scan,
and externals named after the package that declares a type (`_fe_analyzer_shared` for `Token`),
not the package the code imports.

## The grilling, one question at a time

The maintainer asked: "capture it". The agent grilled the note against the wiki one question at a
time, each with a recommended answer. The maintainer answered each with "as recommended".

1. Three new requirements, and the delivered pages stay as they are: a summary of dependencies and
   a short form of cycles under FR-044, next to FR-045, and a summary of `check` under FR-035, next
   to FR-037.
2. The short forms come with an option. Today's output stays the default.
3. The option works for text, for `--format json` and for the MCP tools.
4. One line of the dependency summary holds the pair of elements, the number of references and the
   distinct targets one level finer (module: packages, package: files, file: types, type:
   members). Not the sources: `query dependents` answers that.
5. The short form of a cycle lists its members, then one line per pair of members with a
   dependency between them, in the format of answer 4.
6. The summary of `check` has one line per rule between groups, severity and pair of groups with
   the number of violations, one line per `no-cycles` rule with the number of cycles and one per
   `no-ungrouped` rule with the number of elements. The last line stays. Baselined violations
   count apart. The exit code does not change. With the option, the summary replaces the list of
   violations.
7. All three are Could and unscheduled.
8. The option is `--summary` on `query dependencies`, `query dependents`, `query cycles` and
   `check`, and `summary: true` on their MCP tools. In JSON, `query` lists `pairs` (`from`, `to`,
   `count`, `targets`, `test`) in place of elements with dependencies, and a cycle keeps `members`
   with `pairs` in place of `dependencies`. `check` keeps its `summary`, leaves out `violations`
   and adds `counts` (`rule`, `view`, `severity`, `kind`, `from`, `to`, `count`, `baselined`).
   `format` stays 1.

## The closing round

The agent asked three questions the writing raised, each with a recommended answer. The maintainer
answered "as recommended".

1. `check --summary --format sarif` exits 2, because a SARIF report needs one result per violation.
2. `query path` and `query allowed` reject `--summary` with exit 2, because their answers are short
   already.
3. The targets one level finer than an external package are its types.
