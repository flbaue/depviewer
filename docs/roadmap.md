# Roadmap

What depviewer does today and what comes next. The source of truth is the spec: every item below is
a functional requirement in the [spec wiki](../spec/README.md). Each entry of its
[roadmap](../spec/wiki/roadmap/) is a release on one topic, and every requirement is on exactly one
release, except those under Unscheduled. A feature is in the releases of its requirements. The
planned releases are listed in the order they are planned to be built. A number is a name and stays
when the order changes. Two releases with the same number ship together. When a planned release is
delivered, together with any other of the same number, the maintainer tags it, and the tag publishes
it as a GitHub Release with the binaries. The planned tag of each release assumes the order below
and no minor tag in between. A fix-only patch tag may come at any time. Plans are not promises:
their content and order can change. Nothing on this page changes the spec. It only restates it in
plain words.

## Shipped

The releases without a number group what came out in the tags `v0.1.0` to `v0.4.1` by topic, not by
the order it was built in. The two m6 releases came out as `v0.5.0` and m12 as `v0.6.0`.
The [functional requirements](../spec/wiki/functional-requirements/) in this section have
`delivery: implemented` or `outdated`, except FR-105, whose option a later requirement removed. What
is delivered but not released yet stays under Planned.

### Scanning

A scan finds the modules of a mixed repository, chooses each language's toolchain, skips a language whose toolchain is missing and writes the viewer or the model with the provenance of every language and module. It links the modules of a monorepo, resolves library types from the classpath or the compiled classes, keeps classes with the same name in different modules apart, names the native modules of a Flutter app usefully and uses the project's own toolchain. Misuse of the command line exits with code 2. ([Roadmap entry](../spec/wiki/roadmap/RDM-006-shipped-scanning.md))

- [FR-002 Find modules by their build markers](../spec/wiki/functional-requirements/FR-002-find-modules-by-their-build-markers.md)
- [FR-007 Skip a language whose toolchain is missing](../spec/wiki/functional-requirements/FR-007-skip-a-language-whose-toolchain-is-missing.md)
- [FR-008 Resolve library types from the classpath](../spec/wiki/functional-requirements/FR-008-resolve-library-types-from-the-classpath.md)
- [FR-009 Write the viewer or the model](../spec/wiki/functional-requirements/FR-009-write-the-viewer-or-the-model.md)
- [FR-010 Choose the toolchain in a fixed order](../spec/wiki/functional-requirements/FR-010-choose-the-toolchain-in-a-fixed-order.md)
- [FR-011 Record the provenance of every language and module](../spec/wiki/functional-requirements/FR-011-record-the-provenance-of-every-language-and-module.md)
- [FR-012 Link the modules of a monorepo](../spec/wiki/functional-requirements/FR-012-link-the-modules-of-a-monorepo.md)
- [FR-069 Give native platform modules of Flutter apps useful names](../spec/wiki/functional-requirements/FR-069-give-native-platform-modules-of-flutter-apps-useful-names.md)
- [FR-070 Read dependencies from compiled classes](../spec/wiki/functional-requirements/FR-070-read-dependencies-from-compiled-classes.md)
- [FR-078 Reject misuse of the command line with exit code 2](../spec/wiki/functional-requirements/FR-078-reject-misuse-of-the-command-line-with-exit-code-2.md)
- [FR-099 Keep classes with the same name in different modules](../spec/wiki/functional-requirements/FR-099-keep-classes-with-the-same-name-in-different-modules.md)
- [FR-105 Run the project's build only when trusted](../spec/wiki/functional-requirements/FR-105-run-the-projects-build-only-when-trusted.md)
- [FR-106 Read what an existing build wrote](../spec/wiki/functional-requirements/FR-106-read-what-an-existing-build-wrote.md)

### Languages

Java through the JDK compiler, Kotlin, first by name and since v0.7.0 through the Kotlin compiler, TypeScript and JavaScript through the TypeScript compiler, Dart through the Dart analyzer and Go through its type checker, each extractor behind the one versioned contract. ([Roadmap entry](../spec/wiki/roadmap/RDM-007-shipped-languages.md))

- [FR-003 Analyse Java with the JDK compiler](../spec/wiki/functional-requirements/FR-003-analyse-java-with-the-jdk-compiler.md)
- [FR-004 Analyse Kotlin by name](../spec/wiki/functional-requirements/FR-004-analyse-kotlin-by-name.md)
- [FR-005 Analyse TypeScript and JavaScript with the TypeScript compiler](../spec/wiki/functional-requirements/FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler.md)
- [FR-006 Analyse Dart with the Dart analyzer](../spec/wiki/functional-requirements/FR-006-analyse-dart-with-the-dart-analyzer.md)
- [FR-053 Analyse Go](../spec/wiki/functional-requirements/FR-053-analyse-go.md)
- [FR-060 Map Kotlin declarations to model elements](../spec/wiki/functional-requirements/FR-060-map-kotlin-declarations-to-model-elements.md)
- [FR-061 Resolve Kotlin names in a fixed order](../spec/wiki/functional-requirements/FR-061-resolve-kotlin-names-in-a-fixed-order.md)
- [FR-062 Link Java references to Kotlin declarations](../spec/wiki/functional-requirements/FR-062-link-java-references-to-kotlin-declarations.md)
- [FR-063 Map TypeScript and JavaScript declarations to model elements](../spec/wiki/functional-requirements/FR-063-map-typescript-and-javascript-declarations-to-model-elements.md)
- [FR-064 Derive TypeScript and JavaScript dependencies from the type checker](../spec/wiki/functional-requirements/FR-064-derive-typescript-and-javascript-dependencies-from-the-type-checker.md)
- [FR-065 Map Dart declarations to model elements](../spec/wiki/functional-requirements/FR-065-map-dart-declarations-to-model-elements.md)
- [FR-066 Derive Dart dependencies from the analyzer](../spec/wiki/functional-requirements/FR-066-derive-dart-dependencies-from-the-analyzer.md)
- [FR-067 Choose Dart source folders and skip files that cannot be analysed](../spec/wiki/functional-requirements/FR-067-choose-dart-source-folders-and-skip-files-that-cannot-be-analysed.md)
- [FR-109 Load Go modules as the user's environment says](../spec/wiki/functional-requirements/FR-109-load-go-modules-as-the-user-s-environment-says.md)
- [FR-110 Find Go modules, packages and files](../spec/wiki/functional-requirements/FR-110-find-go-modules-packages-and-files.md)
- [FR-111 Map Go declarations to model elements](../spec/wiki/functional-requirements/FR-111-map-go-declarations-to-model-elements.md)
- [FR-112 Derive Go dependencies from the type checker](../spec/wiki/functional-requirements/FR-112-derive-go-dependencies-from-the-type-checker.md)

### Explore the structure

The viewer opens a model as a collapsible tree with every dependency as an arc. It rolls up the dependencies of collapsed rows, levelizes and sorts siblings, highlights cycles, shows details and references, finds elements by name, shows or hides tests, externals and parent dependencies, and shows the kind and language of every row. ([Roadmap entry](../spec/wiki/roadmap/RDM-008-shipped-explore-the-structure.md))

- [FR-014 Roll up dependencies of collapsed rows](../spec/wiki/functional-requirements/FR-014-roll-up-dependencies-of-collapsed-rows.md)
- [FR-015 Levelize and sort siblings](../spec/wiki/functional-requirements/FR-015-levelize-and-sort-siblings.md)
- [FR-016 Highlight cycles](../spec/wiki/functional-requirements/FR-016-highlight-cycles.md)
- [FR-017 Show details and jump to references](../spec/wiki/functional-requirements/FR-017-show-details-and-jump-to-references.md)
- [FR-018 Find elements by name](../spec/wiki/functional-requirements/FR-018-find-elements-by-name.md)
- [FR-019 Show or hide tests, externals and parent dependencies](../spec/wiki/functional-requirements/FR-019-show-or-hide-tests-externals-and-parent-dependencies.md)
- [FR-020 Open a model in the viewer](../spec/wiki/functional-requirements/FR-020-open-a-model-in-the-viewer.md)
- [FR-068 Show the kind and language of every row](../spec/wiki/functional-requirements/FR-068-show-the-kind-and-language-of-every-row.md)

### Views and the architecture file

Users draw their architecture as views with nested groups, assign code to groups and share views as a file. The architecture file declares the same next to the code and selects code by patterns, with a fixed precedence for each element's group. Saved views carry over to the renamed Android module. ([Roadmap entry](../spec/wiki/roadmap/RDM-009-shipped-views-and-the-architecture-file.md))

- [FR-022 Create views and nested groups](../spec/wiki/functional-requirements/FR-022-create-views-and-nested-groups.md)
- [FR-023 Assign code to groups](../spec/wiki/functional-requirements/FR-023-assign-code-to-groups.md)
- [FR-024 Share views as a file](../spec/wiki/functional-requirements/FR-024-share-views-as-a-file.md)
- [FR-107 Carry saved views over to the renamed Android module](../spec/wiki/functional-requirements/FR-107-carry-saved-views-over-to-the-renamed-android-module.md)
- [FR-026 Read the architecture file](../spec/wiki/functional-requirements/FR-026-read-the-architecture-file.md)
- [FR-027 Select code by patterns](../spec/wiki/functional-requirements/FR-027-select-code-by-patterns.md)
- [FR-028 Decide each element's group by precedence](../spec/wiki/functional-requirements/FR-028-decide-each-elements-group-by-precedence.md)

### Rules and check

The architecture file holds rules: a layer order, forbidden, allowed-only and separated dependencies, no cycles and no ungrouped elements, with test sources exempt by default. The `check` command reports violations as text or versioned JSON with fixed exit codes and accepts existing violations in a baseline. The viewer shows the pattern assignments and marks arcs that break a rule, and keeps rules and patterns on export. ([Roadmap entry](../spec/wiki/roadmap/RDM-010-shipped-rules-and-check.md))

- [FR-030 Enforce a layer order](../spec/wiki/functional-requirements/FR-030-enforce-a-layer-order.md)
- [FR-031 Forbid, allow only or separate dependencies](../spec/wiki/functional-requirements/FR-031-forbid-allow-only-or-separate-dependencies.md)
- [FR-032 Report cycles as violations](../spec/wiki/functional-requirements/FR-032-report-cycles-as-violations.md)
- [FR-033 Require every element to be grouped](../spec/wiki/functional-requirements/FR-033-require-every-element-to-be-grouped.md)
- [FR-034 Exempt test sources by default](../spec/wiki/functional-requirements/FR-034-exempt-test-sources-by-default.md)
- [FR-036 Provide the check command and its exit codes](../spec/wiki/functional-requirements/FR-036-provide-the-check-command-and-its-exit-codes.md)
- [FR-037 Report violations as text](../spec/wiki/functional-requirements/FR-037-report-violations-as-text.md)
- [FR-038 Report violations as versioned JSON](../spec/wiki/functional-requirements/FR-038-report-violations-as-versioned-json.md)
- [FR-039 Accept existing violations in a baseline](../spec/wiki/functional-requirements/FR-039-accept-existing-violations-in-a-baseline.md)
- [FR-041 Show pattern assignments as by pattern](../spec/wiki/functional-requirements/FR-041-show-pattern-assignments-as-by-pattern.md)
- [FR-042 Mark arcs that violate a rule](../spec/wiki/functional-requirements/FR-042-mark-arcs-that-violate-a-rule.md)
- [FR-043 Keep rules and patterns on export](../spec/wiki/functional-requirements/FR-043-keep-rules-and-patterns-on-export.md)

### Agent interface

AI agents query dependents, dependencies, paths and cycles, ask whether a dependency is allowed before they write it, see which dependencies of a change grew a cycle and get the architecture in a few lines. depviewer documents itself for agents, explains each command in its help, gives hooks and a skill to copy and serves scan, query and check over MCP. ([Roadmap entry](../spec/wiki/roadmap/RDM-011-shipped-agent-interface.md))

- [FR-045 Query dependents, dependencies, paths and cycles](../spec/wiki/functional-requirements/FR-045-query-dependents-dependencies-paths-and-cycles.md)
- [FR-046 Document depviewer for AI agents](../spec/wiki/functional-requirements/FR-046-document-depviewer-for-ai-agents.md)
- [FR-047 Serve scan, query and check over MCP](../spec/wiki/functional-requirements/FR-047-serve-scan-query-and-check-over-mcp.md)
- [FR-077 Explain each command in its help](../spec/wiki/functional-requirements/FR-077-explain-each-command-in-its-help.md)
- [FR-080 Mark the new dependencies of a grown cycle](../spec/wiki/functional-requirements/FR-080-mark-the-new-dependencies-of-a-grown-cycle.md)
- [FR-081 Ask whether a dependency is allowed](../spec/wiki/functional-requirements/FR-081-ask-whether-a-dependency-is-allowed.md)
- [FR-082 Describe the architecture in a few lines](../spec/wiki/functional-requirements/FR-082-describe-the-architecture-in-a-few-lines.md)
- [FR-083 Document agent hooks and a skill](../spec/wiki/functional-requirements/FR-083-document-agent-hooks-and-a-skill.md)

### Code review

`check` reports violations as SARIF, can report only what the changed files cause, and a GitHub Action runs it and shows the violations on the pull request. ([Roadmap entry](../spec/wiki/roadmap/RDM-012-shipped-code-review.md))

- [FR-049 Report violations as SARIF](../spec/wiki/functional-requirements/FR-049-report-violations-as-sarif.md)
- [FR-050 Check only the files a change touches](../spec/wiki/functional-requirements/FR-050-check-only-the-files-a-change-touches.md)
- [FR-079 Run the check in a GitHub Action](../spec/wiki/functional-requirements/FR-079-run-the-check-in-a-github-action.md)

### One Go binary

The scanner core is one Go binary that scans, resolves views and the architecture file and runs `check`. It replaced the Java core, ships for six platforms, and a clone builds it like a release with `scripts/build.sh`. ([Roadmap entry](../spec/wiki/roadmap/RDM-013-shipped-one-go-binary.md))

- [FR-072 Scan with the Go core](../spec/wiki/functional-requirements/FR-072-scan-with-the-go-core.md)
- [FR-073 Resolve views and the architecture file in the Go core](../spec/wiki/functional-requirements/FR-073-resolve-views-and-the-architecture-file-in-the-go-core.md)
- [FR-074 Run check in the Go core](../spec/wiki/functional-requirements/FR-074-run-check-in-the-go-core.md)
- [FR-075 Replace the Java core with the binary](../spec/wiki/functional-requirements/FR-075-replace-the-java-core-with-the-binary.md)
- [FR-076 Build release binaries for six platforms](../spec/wiki/functional-requirements/FR-076-build-release-binaries-for-six-platforms.md)
- [FR-108 Build depviewer from a clone like a release](../spec/wiki/functional-requirements/FR-108-build-depviewer-from-a-clone-like-a-release.md)

### m6: easy start

Starting and maintaining the architecture file gets easy: depviewer proposes a draft architecture file from the scanned code, validates the file against a JSON Schema and guides first-time users in the viewer. Released together with [m6: mixed repositories](../spec/wiki/roadmap/RDM-014-m6-mixed-repositories.md) as `v0.5.0` on 2026-12-23. ([Roadmap entry](../spec/wiki/roadmap/RDM-002-m6-easy-start.md))

- [FR-085 Propose a draft architecture file](../spec/wiki/functional-requirements/FR-085-propose-a-draft-architecture-file.md)
- [FR-086 Validate the architecture file with a JSON Schema](../spec/wiki/functional-requirements/FR-086-validate-the-architecture-file-with-a-json-schema.md)
- [FR-094 Guide first-time users in the viewer](../spec/wiki/functional-requirements/FR-094-guide-first-time-users-in-the-viewer.md)

### m6: mixed repositories

The first scan of a mixed repository comes out right without workarounds: folders can be excluded, Java and Kotlin files outside every source root are found, a plain source root's module is named after its project folder, copies of a class in different source sets stay apart, and a language with errors is counted and marked incomplete. These requirements shipped with [m6: easy start](../spec/wiki/roadmap/RDM-002-m6-easy-start.md) and were first planned for it, all but [FR-131](../spec/wiki/functional-requirements/FR-131-keep-classes-with-the-same-name-in-different-source-sets.md), which the maintainer added on 2026-12-22 because FR-117 made its problem visible. They are a release of their own because their topic is the scan, not the architecture file. Both were released as `v0.5.0` on 2026-12-23. ([Roadmap entry](../spec/wiki/roadmap/RDM-014-m6-mixed-repositories.md))

- [FR-116 Exclude folders from a scan](../spec/wiki/functional-requirements/FR-116-exclude-folders-from-a-scan.md)
- [FR-117 Scan Java and Kotlin files outside every source root](../spec/wiki/functional-requirements/FR-117-scan-java-and-kotlin-files-outside-every-source-root.md)
- [FR-118 Name a plain source root's module after its project folder](../spec/wiki/functional-requirements/FR-118-name-a-plain-source-roots-module-after-its-project-folder.md)
- [FR-119 Count errors per language and mark incomplete languages](../spec/wiki/functional-requirements/FR-119-count-errors-per-language-and-mark-incomplete-languages.md)
- [FR-131 Keep classes with the same name in different source sets](../spec/wiki/functional-requirements/FR-131-keep-classes-with-the-same-name-in-different-source-sets.md)

### m12: viewer redesign

The viewer gets a new design: it opens with the broken rules, isolates what a user selects, works on narrow windows and phones, meets WCAG 2.1 AA, and edits the patterns of an architecture file. It shipped after m6 and before m7, although its number is higher. Released as `v0.6.0` on 2026-12-23. ([Roadmap entry](../spec/wiki/roadmap/RDM-019-m12-viewer-redesign.md))

- [FR-139 Use the viewer with the keyboard and a screen reader](../spec/wiki/functional-requirements/FR-139-use-the-viewer-with-the-keyboard-and-a-screen-reader.md)
- [FR-133 Show a plain tree with captioned arcs](../spec/wiki/functional-requirements/FR-133-show-a-plain-tree-with-captioned-arcs.md)
- [FR-134 Choose view, depth and order in one header](../spec/wiki/functional-requirements/FR-134-choose-view-depth-and-order-in-one-header.md)
- [FR-135 Isolate the arcs of a selection](../spec/wiki/functional-requirements/FR-135-isolate-the-arcs-of-a-selection.md)
- [FR-136 Step through search matches without selecting them](../spec/wiki/functional-requirements/FR-136-step-through-search-matches-without-selecting-them.md)
- [FR-137 Assign code to a group from the details](../spec/wiki/functional-requirements/FR-137-assign-code-to-a-group-from-the-details.md)
- [FR-138 Read the viewer on a phone](../spec/wiki/functional-requirements/FR-138-read-the-viewer-on-a-phone.md)
- [FR-132 Group types independently in the viewer](../spec/wiki/functional-requirements/FR-132-group-types-independently-in-the-viewer.md)
- [FR-140 Switch the viewer between rules and cycles](../spec/wiki/functional-requirements/FR-140-switch-the-viewer-between-rules-and-cycles.md)
- [FR-141 Label the arcs and rows that break rules](../spec/wiki/functional-requirements/FR-141-label-the-arcs-and-rows-that-break-rules.md)
- [FR-142 Work through the broken rules in the panel](../spec/wiki/functional-requirements/FR-142-work-through-the-broken-rules-in-the-panel.md)
- [FR-143 Show accepted violations apart from new ones](../spec/wiki/functional-requirements/FR-143-show-accepted-violations-apart-from-new-ones.md)
- [FR-144 Order the groups as in the rules](../spec/wiki/functional-requirements/FR-144-order-the-groups-as-in-the-rules.md)
- [FR-087 Edit patterns in the viewer](../spec/wiki/functional-requirements/FR-087-edit-patterns-in-the-viewer.md)

## Planned

### m13: edit mode

An architect shapes the architecture in the browser: `depviewer edit` opens a project, groups code, edits patterns and all six kinds of rules, shows the effect of each step and saves to the architecture file. Agents can do the same, and each side can review the other's changes. Every scan uses the project's toolchain, without `--trust-project`. The model has a versioned format. `check` fails when code was skipped, and depviewer says how to complete it. Kotlin is analysed with the project's Kotlin compiler. A plain scan shows the architecture it finds, and the viewer file becomes read-only. It ships after m12 and before m7, although its number is higher: the keys of the planned releases stay. When it is delivered, the maintainer tags it. The tag is planned as `v0.7.0`. ([Roadmap entry](../spec/wiki/roadmap/RDM-020-m13-edit-mode.md))

- [FR-147 Use the project's toolchain on every scan](../spec/wiki/functional-requirements/FR-147-use-the-project-s-toolchain-on-every-scan.md)
- [FR-160 Write the model in one versioned format](../spec/wiki/functional-requirements/FR-160-write-the-model-in-one-versioned-format.md)
- [FR-145 Report the gaps of a scan in check](../spec/wiki/functional-requirements/FR-145-report-the-gaps-of-a-scan-in-check.md)
- [FR-148 Say how to complete a scan](../spec/wiki/functional-requirements/FR-148-say-how-to-complete-a-scan.md)
- [FR-163 Read compiled classes over MCP](../spec/wiki/functional-requirements/FR-163-read-compiled-classes-over-mcp.md)
- [FR-052 Analyse Kotlin with the Kotlin compiler](../spec/wiki/functional-requirements/FR-052-analyse-kotlin-with-the-kotlin-compiler.md)
- [FR-164 Report when Kotlin is read with another version](../spec/wiki/functional-requirements/FR-164-report-when-kotlin-is-read-with-another-version.md)
- [FR-150 Open a project in edit mode](../spec/wiki/functional-requirements/FR-150-open-a-project-in-edit-mode.md)
- [FR-157 Show the architecture on every scan](../spec/wiki/functional-requirements/FR-157-show-the-architecture-on-every-scan.md)
- [FR-151 Group code on a draft](../spec/wiki/functional-requirements/FR-151-group-code-on-a-draft.md)
- [FR-153 Save the draft to the architecture file](../spec/wiki/functional-requirements/FR-153-save-the-draft-to-the-architecture-file.md)
- [FR-152 Edit rules with forms](../spec/wiki/functional-requirements/FR-152-edit-rules-with-forms.md)
- [FR-154 Accept violations in edit mode](../spec/wiki/functional-requirements/FR-154-accept-violations-in-edit-mode.md)
- [FR-155 Rescan in edit mode](../spec/wiki/functional-requirements/FR-155-rescan-in-edit-mode.md)
- [FR-158 Review changes to the architecture one by one](../spec/wiki/functional-requirements/FR-158-review-changes-to-the-architecture-one-by-one.md)
- [FR-159 Let agents edit the architecture as developers do](../spec/wiki/functional-requirements/FR-159-let-agents-edit-the-architecture-as-developers-do.md)
- [FR-156 Make the viewer read-only](../spec/wiki/functional-requirements/FR-156-make-the-viewer-read-only.md)

### m7: more languages

depviewer also analyses C#, Python and Swift. Projects on TypeScript 7 are analysed with their own version. After that, depviewer no longer downloads a TypeScript of its own. External packages are told apart by ecosystem first. When it is delivered, the maintainer tags it. The tag is planned as `v0.8.0`. ([Roadmap entry](../spec/wiki/roadmap/RDM-003-m7-more-languages.md))

- [FR-146 Tell external packages of different ecosystems apart](../spec/wiki/functional-requirements/FR-146-tell-external-packages-of-different-ecosystems-apart.md)
- [FR-162 Analyse projects on TypeScript 7](../spec/wiki/functional-requirements/FR-162-analyse-projects-on-typescript-7.md)
- [FR-161 Use only the project's TypeScript](../spec/wiki/functional-requirements/FR-161-use-only-the-project-s-typescript.md)
- [FR-054 Analyse C#](../spec/wiki/functional-requirements/FR-054-analyse-c.md)
- [FR-055 Analyse Python](../spec/wiki/functional-requirements/FR-055-analyse-python.md)
- [FR-056 Analyse Swift](../spec/wiki/functional-requirements/FR-056-analyse-swift.md)

### m8: explore and share

The picture outgrows the tree: the viewer's state travels in a link, a reference opens in the IDE, an overview shows the whole structure, the picture exports as an image, moving an element shows its effect, and a call on an interface follows to its implementations. When it is delivered, the maintainer tags it. The tag is planned as `v0.9.0`. ([Roadmap entry](../spec/wiki/roadmap/RDM-004-m8-explore-and-share.md))

- [FR-089 Show an overview of the whole structure](../spec/wiki/functional-requirements/FR-089-show-an-overview-of-the-whole-structure.md)
- [FR-090 Share the viewer's state as a link](../spec/wiki/functional-requirements/FR-090-share-the-viewers-state-as-a-link.md)
- [FR-091 Export the picture as an image](../spec/wiki/functional-requirements/FR-091-export-the-picture-as-an-image.md)
- [FR-092 Open a reference in the IDE](../spec/wiki/functional-requirements/FR-092-open-a-reference-in-the-ide.md)
- [FR-093 Try moving an element and see the effect](../spec/wiki/functional-requirements/FR-093-try-moving-an-element-and-see-the-effect.md)
- [FR-104 Follow calls on interfaces to their implementations](../spec/wiki/functional-requirements/FR-104-follow-calls-on-interfaces-to-their-implementations.md)

### m9: module dependencies

depviewer reads the module dependencies the build files declare, shows the undeclared and unused ones and checks module dependencies against the build files. The release key is still the one of the release that also held the scan speed, now [m9: scan speed and the cache](../spec/wiki/roadmap/RDM-015-m9-scan-speed-and-the-cache.md). When it and [m9: scan speed and the cache](../spec/wiki/roadmap/RDM-015-m9-scan-speed-and-the-cache.md) are both delivered, the maintainer tags them together. The tag is planned as `v0.10.0`. ([Roadmap entry](../spec/wiki/roadmap/RDM-005-m9-build-and-speed.md))

- [FR-101 Read declared module dependencies from build files](../spec/wiki/functional-requirements/FR-101-read-declared-module-dependencies-from-build-files.md)
- [FR-102 Show undeclared and unused module dependencies](../spec/wiki/functional-requirements/FR-102-show-undeclared-and-unused-module-dependencies.md)
- [FR-103 Check module dependencies against the build files](../spec/wiki/functional-requirements/FR-103-check-module-dependencies-against-the-build-files.md)

### m9: scan speed and the cache

Repeated scans get faster and leave less behind: they reuse the results of unchanged files, rescan when files change and remove old cache folders. These requirements were planned for [m9: module dependencies](../spec/wiki/roadmap/RDM-005-m9-build-and-speed.md) and ship with it. They are a release of their own because their topic is speed and the cache, not the build files. When it and [m9: module dependencies](../spec/wiki/roadmap/RDM-005-m9-build-and-speed.md) are both delivered, the maintainer tags them together. The tag is planned as `v0.10.0`. ([Roadmap entry](../spec/wiki/roadmap/RDM-015-m9-scan-speed-and-the-cache.md))

- [FR-096 Reuse the results of unchanged files](../spec/wiki/functional-requirements/FR-096-reuse-the-results-of-unchanged-files.md)
- [FR-097 Rescan when files change](../spec/wiki/functional-requirements/FR-097-rescan-when-files-change.md)
- [FR-098 Remove old cache folders](../spec/wiki/functional-requirements/FR-098-remove-old-cache-folders.md)

### m10: answers at a glance

`query` and `check` answer in a form an agent or a person reads at a glance: dependencies between elements summarised, cycles in short and violations summarised by rule. When it is delivered, the maintainer tags it. The tag is planned as `v0.11.0`. ([Roadmap entry](../spec/wiki/roadmap/RDM-016-m10-answers-at-a-glance.md))

- [FR-113 Summarise dependencies between elements](../spec/wiki/functional-requirements/FR-113-summarise-dependencies-between-elements.md)
- [FR-114 Show cycles in short](../spec/wiki/functional-requirements/FR-114-show-cycles-in-short.md)
- [FR-115 Summarise the violations by rule](../spec/wiki/functional-requirements/FR-115-summarise-the-violations-by-rule.md)

### m11: structure over time

depviewer evaluates and compares the structure. `depviewer evaluate mmi` scores the code after Carola Lilienthal's Modularity Maturity Index from 0 to 10: how much code is assigned to domain groups and layers, how balanced their sizes are, the proportions, the layering violations, the cycles and the pattern consistency, each criterion with its value and score, and with `--before` how they changed against an earlier model. The viewer shows the evaluation, which edit mode updates while the user edits a view, and lists removed dependencies, and the MCP server gets an `evaluate` tool. More evaluation models can follow under the same command. `depviewer diff` shows the dependencies a change added and removed, rolled up to a level, and the violations it added and resolved, and the viewer colours the added and removed arcs. `no-cycles` takes a limit on the size of a cycle, and `no-growth` warns on each new pair of groups. When it is delivered, the maintainer tags it. The tag is planned as `v0.12.0`. ([Roadmap entry](../spec/wiki/roadmap/RDM-017-m11-structure-over-time.md))

- [FR-059 Diff two scans or branches](../spec/wiki/functional-requirements/FR-059-diff-two-scans-or-branches.md)
- [FR-120 Allow small cycles and flag new dependencies between groups](../spec/wiki/functional-requirements/FR-120-allow-small-cycles-and-flag-new-dependencies-between-groups.md)
- [FR-123 Evaluate the architecture with an evaluation model](../spec/wiki/functional-requirements/FR-123-evaluate-the-architecture-with-an-evaluation-model.md)
- [FR-122 Evaluate with the Modularity Maturity Index](../spec/wiki/functional-requirements/FR-122-evaluate-with-the-modularity-maturity-index.md)
- [FR-130 Record the cyclomatic complexity of methods](../spec/wiki/functional-requirements/FR-130-record-the-cyclomatic-complexity-of-methods.md)
- [FR-121 Show evaluation results in the viewer and over MCP](../spec/wiki/functional-requirements/FR-121-show-evaluation-results-in-the-viewer-and-over-mcp.md)

## Unscheduled

The maintainer has yet to schedule these requirements.

### Evaluation models after the Modularity Maturity Index on m11

- [Evaluate with the package metrics of Robert C. Martin](../spec/wiki/functional-requirements/FR-124-evaluate-with-the-package-metrics-of-robert-c-martin.md) (FR-124)
- [Evaluate with the levelization metrics of John Lakos](../spec/wiki/functional-requirements/FR-125-evaluate-with-the-levelization-metrics-of-john-lakos.md) (FR-125)
- [Evaluate with the component measures of the SIG maintainability model](../spec/wiki/functional-requirements/FR-126-evaluate-with-the-component-measures-of-the-sig-maintainabil.md) (FR-126)
- [Evaluate with propagation cost and core size](../spec/wiki/functional-requirements/FR-127-evaluate-with-propagation-cost-and-core-size.md) (FR-127)
- [Evaluate with the decoupling level](../spec/wiki/functional-requirements/FR-128-evaluate-with-the-decoupling-level.md) (FR-128)
- [Evaluate change coupling and hotspots from the Git history](../spec/wiki/functional-requirements/FR-129-evaluate-change-coupling-and-hotspots-from-the-git-history.md) (FR-129)
