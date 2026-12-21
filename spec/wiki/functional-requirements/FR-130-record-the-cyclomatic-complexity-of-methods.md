---
id: FR-130
type: functional-requirement
title: Record the cyclomatic complexity of methods
status: draft
created: 2026-12-14
updated: 2026-12-21
sources: ["[[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]", "[[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]"]
related: []
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-057-measure-and-compare-structure-over-time]]"]
building-blocks: ["[[BB-011-jvm-extractor]]", "[[BB-009-typescript-extractor]]", "[[BB-010-dart-extractor]]", "[[BB-017-go-extractor]]", "[[BB-016-go-scanner-core]]"]
priority: Could
lane: backbone
order: 5
goal: ["[[GOAL-005-the-real-structure-of-a-code-base-at-a-glance]]"]
delivery:
delivery-checked:
---

# Record the cyclomatic complexity of methods

## Rationale

Criterion 1.3.4 of the Modularity Maturity Index counts the methods with a high cyclomatic complexity, and the model has no complexity yet. Lines are there already: every type and member has its `loc` ([[SRC-060-mmi-analyzer-a-claude-code-skill-that-scores-the-modularity]]).

## Requirement

Every extractor gives every method, constructor and function a `cc`, its cyclomatic complexity: one plus its decision points. It is an optional field of the fragment, so the extractor contract stays at version 1 ([[CC-002-extractor-contract]]), and the core carries it into the model. A model without `cc`, such as one from an earlier scan, leaves criterion 1.3.4 of [[FR-122-evaluate-with-the-modularity-maturity-index]] without a value.

The decision points of Java, Kotlin, TypeScript, JavaScript, Dart and Go are each `if` and `else if` (an `else` does not count), each loop, each `case` or `when` branch that is not the default, each `catch`, each `&&` and `||`, each conditional expression `?:`, Kotlin's Elvis operator `?:` and the `??` of TypeScript, JavaScript and Dart, as each language spells them. The assignments `&&=`, `||=` and `??=` count as their operator. The safe call and optional chaining `?.` do not count. The decision points of a lambda, anonymous function or local function count toward the innermost method, constructor or function of the model around it, as do those of a method of an anonymous class or object expression that the model does not hold as an element of its own. Decision points outside any method, constructor or function, such as in a field or property initializer, an initializer block or top-level code, count toward no `cc`.

> [!assumption] The maintainer chose Kotlin's `?:` and Dart's `??` and not `?.` ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]). The rules for `else`, for the `??` of TypeScript and JavaScript, for the assignments, for lambdas, for anonymous classes and object expressions and for code outside methods are the agent's proposals.

## Acceptance criteria

- [ ] In the fixture's model, `OrderService.place` has `cc` 1, and a method with one `if` and one `&&` has `cc` 3, in each language's fixture.
- [ ] A Kotlin function with one Elvis `?:` and two safe calls `?.` has `cc` 2, and a Dart function with one `??` has `cc` 2.
- [ ] A Java method with `if`, `else if` and `else` and a lambda that holds a conditional expression `?:` has `cc` 4, a TypeScript function with `a ??= b` and `x?.y` has `cc` 2, a lambda in a Java field initializer adds to no `cc`, and a Java method that creates an anonymous class whose method holds one `if` has `cc` 2 unless the model holds that method as an element of its own.
- [ ] A Go function with a `switch` of three cases and a `default` has `cc` 4.
- [ ] A model without `cc` still loads in the viewer and in `check`, and `evaluate mmi` names 1.3.4 as without a value.

## Hierarchy

- **Parent:** [[FR-057-measure-and-compare-structure-over-time]]
- **Children:** none.
