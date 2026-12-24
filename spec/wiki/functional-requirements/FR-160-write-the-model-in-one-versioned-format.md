---
id: FR-160
type: functional-requirement
title: Write the model in one versioned format
status: review
created: 2026-12-23
updated: 2026-12-24
sources: ["[[SRC-070-chat-use-the-project-s-toolchain-without-asking-for-trust]]"]
related: ["[[ISS-066-the-model-has-no-format-version-and-no-explicit-keys]]", "[[FR-145-report-the-gaps-of-a-scan-in-check]]", "[[FR-146-tell-external-packages-of-different-ecosystems-apart]]", "[[CC-001-the-model-as-the-contract-between-scanner-and-viewer]]", "[[CC-003-persisted-view-keys]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]", "[[BB-013-viewer]]"]
priority: Should
lane: backbone
order:
goal: ["[[GOAL-004-one-answer-in-every-interface]]"]
delivery: implemented
delivery-checked: 2026-12-24T00:11:34+00:00
---

# Write the model in one versioned format

## Rationale

The model does not say which format it has, and the core and the viewer each work out keys and languages from names ([[ISS-066-the-model-has-no-format-version-and-no-explicit-keys]]). [[FR-145-report-the-gaps-of-a-scan-in-check]] and [[FR-146-tell-external-packages-of-different-ecosystems-apart]] both extend it. One format defined first changes it once.

## Requirement

The model ([[CC-001-the-model-as-the-contract-between-scanner-and-viewer]]) gets these fields in one step:

- **`format`**, a whole number that starts at 1. It rises when an earlier reader would misread the model, not when an optional field joins.
- **Skipped inputs:** each module or language that was not scanned, with the reason. The list is there when it is empty, so a reader can tell "nothing skipped" from "not recorded".
- **Keys:** each element that has a [[DT-012-persisted-view-key]] carries it. The core builds them, and the viewer and the resolver only read them. All keys stay as they are today ([[CON-006-persisted-view-keys-keep-their-meaning]]).
- **Languages:** each file carries the language its extractor scanned it as.
- **Ecosystems:** each external package and type carries `jvm`, `npm`, `go` or `dart`. Two ecosystems with one package name stay one element until [[FR-146-tell-external-packages-of-different-ecosystems-apart]] is built, and it then names both.

A model without `format` is from an earlier version. depviewer still reads it, works out keys and languages as today and treats skipped inputs as unknown. A model with a higher `format` than depviewer knows exits 2 with a message that names both numbers, in every command that reads one. The viewer refuses it with the same message and keeps the model it shows ([[FR-020-open-a-model-in-the-viewer]]).

The PR that builds this updates [[CC-001-the-model-as-the-contract-between-scanner-and-viewer]].

## Acceptance criteria

- [x] A model of `test/fixture` has `format` 1, an empty list of skipped inputs, and the language of every file.
- [x] Every key in that model equals the key the core and the viewer build today, for modules, packages, files, types and externals.
- [x] `check --model` gives the same violations for a model of the fixture written before this change and one written after it.
- [x] `check --model` on a model with `format` 2 exits 2 and names 2 and 1, and *Open…* in the viewer shows the message and keeps the tree.
- [x] In a `format` 1 model with one key changed by hand, the viewer and `check` use the changed key.
- [x] A model of a project with a Go and a Dart module, written without a Dart SDK, lists the Dart module as skipped with the reason.
- [x] In a project where Go and Node both use a package `os`, that external names both ecosystems.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.
