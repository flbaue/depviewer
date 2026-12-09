---
id: FR-069
type: functional-requirement
title: "Give native platform modules of Flutter apps useful names"
status: review
created: 2026-11-27
updated: 2026-12-09
sources: ["[[SRC-019-github-issue-3-flutter-projects-native-platform-code-shows-up-as-an-unhelpful-app]]", "[[SRC-054-chat-the-open-gaps-of-m5]]"]
related: ["[[FR-107-carry-saved-views-over-to-the-renamed-android-module]]"]
tags: [functional-requirement]
notation: prose
level: requirement
parent: ["[[FR-001-scan-a-code-base-into-one-model]]"]
building-blocks: ["[[BB-016-go-scanner-core]]"]
priority: Could
release: m5-scan-precision
lane: backbone
order: 13
goal: []
delivery: outdated
delivery-checked: "2026-12-09T08:34:50Z"
---

# Give native platform modules of Flutter apps useful names

## Rationale

In a Flutter app the Android code under `android/` is found as a JVM module named after its Gradle folder, usually `app`. The name says little next to the Dart packages, and `GeneratedPluginRegistrant.java` adds dozens of unresolved references because the Android and Flutter jars are not on the classpath.

## Requirement

A JVM module whose folder is `android/app` or `android/` itself of a Flutter app is named `android (<app>)`, where `<app>` is the `name` from the app's `pubspec.yaml`. Any other JVM module below `android/`, also one below `android/app`, is named after its folder's path below the app, such as `android/lib (<app>)` or `android/app/feature (<app>)`, so each stays a module of its own. `GeneratedPluginRegistrant.java` is not scanned. There is no option to leave native code out. References between Dart and native code are not guessed ([[CTX-001-depviewer-context]]). `ios/` (Swift, Objective-C) is not scanned, and the docs say so.

## Acceptance criteria

- [x] Scanning a Flutter app `my_app` with an `android/` folder gives a module `android (my_app)` and none named only `app`.
- [x] `GeneratedPluginRegistrant.java` is not in the model and adds nothing to the error count.
- [ ] With a second module in `android/lib`, the scan gives the modules `android (my_app)` and `android/lib (my_app)`.

## Hierarchy

- **Parent:** [[FR-001-scan-a-code-base-into-one-model]]
- **Children:** none.

> [!note] Open points
> Chosen by the [[STK-004-maintainer]] on 2026-11-27: rename and skip, no `--no-native` option.
