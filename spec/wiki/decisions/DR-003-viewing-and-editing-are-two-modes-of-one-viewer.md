---
id: DR-003
type: decision-record
title: Viewing and editing are two modes of one viewer
status: draft
created: 2026-12-23
updated: 2026-12-23
sources: ["[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: []
tags: [decision-record]
aliases: []
kind: architecture
decided: "2026-12-23"
decision-makers: [Florian Bauer]
consulted: []
informed: []
drivers: ["[[GOAL-004-one-answer-in-every-interface]]", "[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]", "[[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]"]
amends: []
superseded-by: []
---

# Viewing and editing are two modes of one viewer

> follows [[MADR]]

## Context and Problem Statement

The viewer is one HTML file that works offline ([[CON-002-the-viewer-is-one-self-contained-html-file]]). Architects now also group code and write patterns in it, and want to write rules. The file cannot save into the project, scan again or resolve a pattern, and its browser copy competes with the architecture file. Where should editing happen?

## Decision Drivers

- One answer in every interface ([[GOAL-004-one-answer-in-every-interface]]).
- The result stays shareable without setup ([[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]).
- One binary, standard library only ([[CON-013-the-scanner-core-is-go-with-the-standard-library-only]]).

## Considered Options

1. Edit in the HTML file, and export a file to copy into the project.
2. A local web server in the binary for editing, and a read-only HTML file.
3. A desktop app or an IDE plugin.

## Decision Outcome

Chosen option: **2**, because the core then checks each change, the architecture file is the only copy, and the shared file stays simple. Both modes are built from the same viewer code: edit mode adds functions to it.

### Consequences

- Good: no second rule check in JavaScript, no conflict between browser and file, and agents and people work on the same file and review each other's changes ([[FR-158-review-changes-to-the-architecture-one-by-one]]).
- Bad: the binary gets a server to secure ([[QR-015-edit-mode-answers-only-its-own-browser-tab]]), both modes need UI scenarios, and nobody can sketch groups in a file they were sent. Views saved in browsers are lost, which the beta allows ([[CON-006-persisted-view-keys-keep-their-meaning]]).

### Confirmation

The viewer offers no editing ([[FR-156-make-the-viewer-read-only]]). What edit mode shows is what `check` reports for the saved file ([[FR-153-save-the-draft-to-the-architecture-file]]).

## Pros and Cons of the Options

- **1:** no server, but a second rule check for a preview, and a file to copy by hand.
- **3:** saves directly too, but needs an installer or one plugin per IDE.
