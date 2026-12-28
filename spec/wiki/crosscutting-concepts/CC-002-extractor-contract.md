---
id: CC-002
type: crosscutting-concept
title: Extractor contract
status: review
created: 2026-11-27
updated: 2026-12-25
sources: ["[[SRC-003-adr-0001-architecture-for-language-support]]", "[[SRC-011-spec-multi-language-architecture]]", "[[SRC-026-github-issue-10-extractor-contract-v1-versioned-spec-describe-handshake-and-confor]]", "[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]"]
related: ["[[CC-009-fragment-format]]", "[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]", "[[ISS-005-is-the-extractor-request-sent-on-stdin-or-in-a-file]]", "[[BB-005-json-reader]]", "[[FR-010-choose-the-toolchain-in-a-fixed-order]]", "[[FR-012-link-the-modules-of-a-monorepo]]", "[[ISS-024-small-contradictions-between-pages]]", "[[ISS-046-how-should-extractor-tests-compare-equivalent-source-forms]]", "[[FR-148-say-how-to-complete-a-scan]]", "[[ISS-192-kotlin-row-parsing-breaks-on-paths-containing-at]]", "[[ISS-194-jvm-extractor-catches-only-failed-exception]]"]
tags: [crosscutting-concept]
category: patterns
applies-to: ["[[BB-016-go-scanner-core]]", "[[BB-009-typescript-extractor]]", "[[BB-010-dart-extractor]]", "[[BB-011-jvm-extractor]]", "[[BB-017-go-extractor]]"]
drivers: ["[[CON-010-extractors-pin-their-dependencies]]"]
decisions: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]"]
state: current
superseded-by:
---

# Extractor contract

> follows [[arc42]] (section 8)

## Concept

Every extractor speaks one versioned contract, version **1**, extending [[CC-009-fragment-format]] ([[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]], [[SRC-026-github-issue-10-extractor-contract-v1-versioned-spec-describe-handshake-and-confor|issue #10]]). `internal/toolchain` holds the core's side, `Contract = 1`. All four extractors speak it: jvm ([[BB-011-jvm-extractor]]), TypeScript, Dart and Go ([[BB-017-go-extractor]]).

**Handshake.** `<extractor> --describe <toolchain> <source>` prints one JSON object on stdout and exits 0: `name` and `version` of the extractor, `contract` (1), `languages`, `exact` (whether it resolves references exactly), and `toolchain`: `tool`, `version`, `source`, `path`, `supported`, `range`, and `problem` when it is not supported. The core asks it for every candidate toolchain ([[FR-010-choose-the-toolchain-in-a-fixed-order]]). An extractor whose `contract` is not 1 is reported and its language skipped.

**Request.** One run per scan and chosen toolchain ([[FR-012-link-the-modules-of-a-monorepo]]). The core writes a JSON file and passes its path as the only argument ([[ISS-005-is-the-extractor-request-sent-on-stdin-or-in-a-file]]):

```jsonc
{ "contract": 1, "language": "typescript",
  "root": "/abs/shop", "module": "shop-web",          // the first module, for one-module extractors
  "toolchain": { "tool": "typescript", "version": "5.9.3", "path": "/abs/node_modules/typescript" },
  "options": { "tests": true },                         // plus language-specific options
  "modules": [ { "name": "shop-web", "root": "/abs/shop" } ],
  "files": [ { "path": "src/cart.ts", "test": false, "module": "shop-web", "root": "/abs/shop" } ] }
```

The core computes the file lists and test flags; paths are relative to the file's module. An extractor ignores fields it does not know.

**Output.** The fragment of [[CC-009-fragment-format]] on stdout, with `contract` (1). Optional additions of version 1:

- `packageSep`: `"."` for dotted packages (Java, Kotlin); default `"/"` for folders.
- `packages`: `[{module, package}]`, created before the nodes, e.g. a package no file creates.
- `languages`: `[{language, modules, tool, version, exact, source?, errors?}]` when one run covers several languages, e.g. Java and Kotlin; the core records each as provenance ([[FR-011-record-the-provenance-of-every-language-and-module]]). `errors` is the part of the fragment's `errors` that belongs to the entry; errors no entry claims count for the first one. An entry with an empty `modules` holds the errors of modules that did not load ([[FR-119-count-errors-per-language-and-mark-incomplete-languages]]). Without `languages`, the run's language, toolchain and errors are recorded.
- `skipped`: `[{module, reason, language?}]`, the modules the extractor left out itself, e.g. a Go module that does not load. With `language`, one of `languages` or of the run, only that language of the module was left out. The core adds them to the model's list ([[FR-160-write-the-model-in-one-versioned-format]]). A reason names no local path.
- `causes`: `[{code, module?, language?, names?}]`, why a module has errors or was left out, once per cause and module. `code` is one of [[FR-148-say-how-to-complete-a-scan]], `language` one of `languages`, `names` what is missing, e.g. the packages. The core adds the texts. It ignores a code it does not know, and gives errors without a cause `other-errors`.
- A file may carry `lang`, the language it was scanned as, with the names of `languages`. Without it the core takes the language from the extension.
- A node of kind `package` with `module` and `package` (no id) creates that package at that place, so an extractor keeps the order of package nodes; otherwise a file creates its package.
- An external may carry `q` (its qualified name) and `kind`.
- An edge carries either `line` (one reference) or `count` and `lines` (several references, aggregated).

The core rejects a fragment whose `contract` is not 1 and skips the run's modules with a note. It ignores unknown fields. A node with a missing parent or name, a file without a path, or an edge with a missing endpoint is dropped with a warning.

**Diagnostics.** Lines on stderr start with the fragment's language, e.g. `dart: shop_app: 1 file(s) skipped`. A line break in a name is written as a space ([[CC-004-names-from-scanned-code-are-untrusted]]). Errors the toolchain reports are counted in the fragment's `errors`. A non-zero exit skips the run with a note. A fragment the core cannot read (not an object; `packages`, `nodes`, `externals`, `edges`, `skipped` or `causes` present but not a list of objects; `lines` that are not numbers) is skipped whole, so nothing of it enters the model.

**Required extractor.** The jvm extractor ([[BB-011-jvm-extractor]]) is the exception to every "skipped" above: a scan or `check` without Java and Kotlin would look clean. If no JDK can run it, the binary was built without it ([[FR-108-build-depviewer-from-a-clone-like-a-release]]), it speaks another contract, fails or prints a fragment the core rejects, the scan stops with an error and writes no model, and `check` exits 2.

**Kotlin's compiler.** The jvm extractor needs a second toolchain for Kotlin code. The core passes its candidates, the first choice first, as the option `kotlin`: `[{version, source, path, jars}]`. The extractor takes the first one it supports and names the others on stderr. `languages` records the one it took, with three more fields: `range`, the supported versions as text, `supported`, the versions among the candidates that are in it, and `read`, the modules with a file that the compiler read. The core compares the declared versions with them ([[FR-164-report-when-kotlin-is-read-with-another-version]]). Without one it leaves the Kotlin code out, with `skipped` and the cause `toolchain-missing` for `kotlin`, and Java is still scanned ([[FR-052-analyse-kotlin-with-the-kotlin-compiler]]).

**Conformance.** `DEPVIEWER_FRAGMENTS=<folder>` keeps every run's request and raw fragment. `test/checks/contract.py <request> <fragment>` checks one run without knowing its language: the contract version, the shape, unique ids, parents before children, allowed node and edge kinds, every edge endpoint known, lines inside their file, and every file in a module and a file of the request. `scripts/check.sh` runs it on every extractor's run over its fixture, and first on broken fragments it must reject.
