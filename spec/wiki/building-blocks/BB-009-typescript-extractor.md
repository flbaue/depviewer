---
id: BB-009
type: building-block
title: TypeScript extractor
status: accepted
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-013-spec-typescript-and-javascript-support]]", "[[SRC-011-spec-multi-language-architecture]]"]
related: ["[[ISS-115-one-deeply-nested-file-loses-all-typescript-and-javascript-c]]", "[[ISS-116-typescript-5-0-is-declared-supported-but-crashes-the-extract]]", "[[ISS-117-a-tsconfig-that-only-references-other-configs-is-read-as-emp]]", "[[ISS-118-exported-destructured-constants-lose-their-file]]", "[[ISS-119-a-lazy-import-gives-no-edge]]", "[[ISS-120-declaration-files-of-a-project-are-never-loaded]]", "[[ISS-121-an-import-that-does-not-resolve-gives-no-external]]", "[[ISS-122-the-folder-a-scan-starts-in-changes-the-typescript-result]]", "[[ISS-123-commonjs-exports-are-not-elements]]", "[[ISS-124-calls-of-overloaded-functions-link-to-the-first-overload]]", "[[ISS-125-namespaces-and-mixin-calls-count-as-base-types]]", "[[ISS-126-some-typescript-externals-get-the-wrong-package-or-name]]", "[[ISS-127-built-sibling-packages-lose-their-package-name]]", "[[ISS-128-re-exports-and-side-effect-imports-leave-no-trace-in-typescr]]", "[[ISS-129-vue-and-svelte-files-are-left-out-without-a-note]]", "[[ISS-131-a-tsconfig-above-the-module-is-not-found]]", "[[ISS-132-errors-in-a-tsconfig-are-not-reported]]", "[[ISS-133-every-typescript-module-costs-two-full-programs]]", "[[ISS-134-names-in-javascript-files-without-imports-link-across-files]]", "[[ISS-135-a-symlinked-source-file-replaces-the-original]]", "[[ISS-136-typescript-declarations-that-share-a-name-become-one-node]]", "[[ISS-137-a-call-on-a-union-type-links-only-to-its-first-member]]", "[[ISS-138-destructured-parameters-lose-the-member]]", "[[ISS-139-calls-through-a-type-assertion-count-as-accesses]]", "[[ISS-140-the-use-of-a-component-in-jsx-is-an-access-and-can-count-twi]]", "[[ISS-141-the-count-of-module-exports-depends-on-the-typescript-versio]]", "[[ISS-142-a-nocheck-comment-hides-unresolved-names-in-typescript]]", "[[ISS-143-types-in-jsdoc-give-no-edges]]", "[[ISS-144-a-default-export-of-an-expression-is-not-an-element]]", "[[ISS-146-overlapping-inputs-report-files-that-could-not-be-loaded]]", "[[ISS-147-files-that-could-not-be-loaded-are-not-counted-as-errors]]", "[[ISS-148-a-type-parameter-gives-an-edge-from-a-method-to-its-own-clas]]"]
tags: [building-block]
parent: "[[CTX-001-depviewer-context]]"
drivers: ["[[FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler]]", "[[FR-012-link-the-modules-of-a-monorepo]]", "[[CON-010-extractors-pin-their-dependencies]]"]
decisions: ["[[DR-001-every-language-is-analysed-by-an-extractor-behind-one-versioned-contract]]"]
uses: ["[[EIF-003-node-js-with-the-typescript-compiler]]"]
location: extractors/typescript/
state: current
superseded-by:
---

# TypeScript extractor

> follows [[arc42]] (section 5, black box)

## Purpose / Responsibility

`extract.mjs` on the TypeScript compiler API. Analyses the TypeScript and JavaScript files of all modules of a scan that use the same TypeScript in one run, one program per module with its own `tsconfig.json`, and prints one fragment, so an import of a sibling workspace package links to its declarations ([[FR-012-link-the-modules-of-a-monorepo]]).

## Interfaces

- **Provides:** the fragment format of [[CC-002-extractor-contract]] on stdout.
- **Needs:** [[EIF-003-node-js-with-the-typescript-compiler]].
