---
id: FR-107
type: functional-requirement
title: "Carry saved views over to the renamed Android module"
status: deprecated
created: 2026-12-09
updated: 2027-01-01
sources: ["[[SRC-054-chat-the-open-gaps-of-m5]]", "[[SRC-071-chat-edit-mode-and-a-read-only-viewer]]"]
related: ["[[FR-069-give-native-platform-modules-of-flutter-apps-useful-names]]", "[[CON-006-persisted-view-keys-keep-their-meaning]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-021-draw-the-architecture-as-views-and-groups]]"]
building-blocks: ["[[BB-013-viewer]]"]
priority: Should
lane: backbone
order: 4
goal: []
delivery: removed
delivery-checked: "2027-01-01T06:16:39+00:00"
---

# Carry saved views over to the renamed Android module

> Replaced by [[FR-156-make-the-viewer-read-only]]. No view is stored in the browser any more. An architecture file that names the module `app` is changed by hand, as the docs say.

## Rationale

[[FR-069-give-native-platform-modules-of-flutter-apps-useful-names]] renames the module of a Flutter app's Android code from its Gradle folder, usually `app`, to `android (<app>)`. Views saved before assign its elements with the keys `R:app`, `P:app:<package>` and `F:app:<path>`, which then match nothing. [[CON-006-persisted-view-keys-keep-their-meaning]] asks for a migration in `loadViews()` when such a change cannot be avoided.

## Requirement

When the viewer loads a view, from browser storage, from an imported views file or as embedded from the architecture file, and a key `R:app`, `P:app:…` or `F:app:…` names the module `app` while the model has no module `app` and exactly one module whose name starts with `android (`, the viewer moves the key's assignment to the same key of that module. If the view already assigns that key, its own assignment wins and the old one is dropped. Other keys stay as they are. The architecture file that `check` reads is not migrated; the docs say how to change it.

## Acceptance criteria

- [x] A view saved with `R:app` and `P:app:com.example.my_app` in a group, loaded with a model whose module is `android (my_app)`, shows that module and package in the group.
- [x] With a model that has a module `app`, or two modules starting with `android (`, the keys of `app` are not moved.
- [x] An imported views file with `R:app` is migrated the same way, and a view that assigns both `R:app` and `R:android (my_app)` keeps the assignment of `R:android (my_app)`.

## Hierarchy

- **Parent:** [[FR-021-draw-the-architecture-as-views-and-groups]]
- **Children:** none.

> [!assumption]
> `priority: Should` is the agent's choice, not asked: [[CON-006-persisted-view-keys-keep-their-meaning]] treats lost views as a breaking change. The maintainer may lower it.
