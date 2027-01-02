---
id: FR-064
type: functional-requirement
title: "Derive TypeScript and JavaScript dependencies from the type checker"
status: review
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-013-spec-typescript-and-javascript-support]]"]
related: ["[[ISS-039-java-and-typescript-treat-type-arguments-as-base-types]]", "[[ISS-041-bracket-calls-and-destructuring-lose-method-dependencies]]", "[[ISS-042-parentheses-turn-javascript-and-typescript-calls-into-access]]", "[[ISS-043-javascript-can-report-zero-errors-for-an-unresolved-call]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler]]"]
building-blocks: ["[[BB-009-typescript-extractor]]"]
priority: Must
lane: backbone
order: 2
goal: []
delivery: implemented
delivery-checked: "2027-01-02T18:39:01+00:00"
---

# Derive TypeScript and JavaScript dependencies from the type checker

## Rationale

The type checker resolves names exactly, so dependencies are as exact as javac's for Java.

## Requirement

Every identifier in a declaration (signature, initializer, body, decorator) that the type checker resolves gives an edge from the innermost declaring element. Top-level statements that are not declarations count for the file.

- A project declaration is the target; import aliases and re-exports are followed to the original.
- A declaration in `node_modules` gives an external package (scoped names kept, `@types/x` becomes `x`) with the top-level exported name.
- The standard library (`lib.*.d.ts`) gives the external package `(builtin)`.

Edge kinds: heritage `extends` and `implements`, but `uses` for a type argument of the base type; a callee is `call`, also in parentheses; `new X()` is `new` to the constructor, else the class; property access and variable reads and writes are `access`; everything else is `uses`. Imports give no edge. `Service["run"]` with a literal key is read as `Service.run`, and a `const` destructured from an object as the member it takes. A dynamic key is not guessed. Unresolved names are counted in `errors`, also in JavaScript the compiler does not check, where a name without any declaration is one error.

## Acceptance criteria

- [ ] A re-export through `index.ts` links to the original declaration.
- [ ] `new Map()` gives a `new` edge to `(builtin).Map`.
- [ ] `Service.run()`, `Service["run"]()`, `(Service.run)()` and `const { run } = Service; run()` give the same `call` edge.
- [ ] `class Child extends Box<Payload>` gives `extends` to `Box` and `uses` to `Payload`.
- [ ] A call to an undeclared name in a `.js` file is one error, with and without `// @ts-check`.

## Hierarchy

- **Parent:** [[FR-005-analyse-typescript-and-javascript-with-the-typescript-compiler]]
- **Children:** none.
