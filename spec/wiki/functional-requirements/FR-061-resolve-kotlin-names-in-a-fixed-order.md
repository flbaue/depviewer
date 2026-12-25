---
id: FR-061
type: functional-requirement
title: "Resolve Kotlin names in a fixed order"
status: deprecated
created: 2026-11-27
updated: 2026-12-24
sources: ["[[SRC-012-spec-kotlin-support]]"]
related: ["[[ISS-010-name-based-kotlin-can-miss-or-misplace-violations]]", "[[ISS-048-kotlin-loses-calls-to-an-extension-on-a-type-alias]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-004-analyse-kotlin-by-name]]"]
building-blocks: ["[[BB-008-kotlin-scanner]]"]
priority: Must
lane: backbone
order: 2
goal: []
delivery: removed
delivery-checked: "2026-12-24T20:45:00+00:00"
---

# Resolve Kotlin names in a fixed order

**Deprecated** on 2026-12-24: the Kotlin compiler resolves the names ([[FR-052-analyse-kotlin-with-the-kotlin-compiler]]).

## Rationale

Without a type checker, a fixed order keeps name resolution predictable, and an ambiguous name produces no edge ([[QR-004-no-dependency-is-invented]]).

## Requirement

1. **Types:** enclosing classes and their nested types, explicit imports (with `as` aliases), the same package, star imports, then Kotlin built-ins (external `kotlin.*`). Package-qualified names resolve too.
2. **Constructor calls** `Type(...)` give a `new` edge to the constructor, or to the type if it declares none.
3. **Members with a receiver** `x.name`: the receiver type comes from a declared `name: Type`, a local `val x = Type(...)` up to the end of its block, a property or function with a declared or simply inferred type (including chains such as `event.order.total()`), `this`/`super`, or a type name. Members are looked up in the type, its companion, its supertypes and its extension functions. An extension on a type alias is one on the project class the alias names, also through other aliases. An extension imported under another name is found by that name. If the alias names a library class, only a use through the alias or an import of the extension by name links to it. If it names a function type, or a library type of a project type such as `List<Item>`, only a use through the alias does. The same goes for an extension declared directly on such a type, as in `fun Box<User>.last()`, where `Box` is an alias. `order.status` finds the Java getter `getStatus()`.
4. **Unknown receiver** (e.g. `it`): linked only if exactly one type used by the declaration, else by its class's property types, has a member of that name. If several used types have one, the property types are not asked.
5. **Names without receiver:** members of enclosing classes (with companions and supertypes), top-level declarations of the package, imported functions, star imports.
6. **Supertypes:** `extends` for `: Base()`, for interface to interface and for known classes, else `implements`.
7. **Nested library classes:** `Map.Entry` is an external type of its own, and the declaration depends on it and on `Map`. A name in capitals only, such as `RegexOption.IGNORE_CASE`, is taken for a constant and counts for its class. In an expression, the name is a class where only a class can stand: in any type, before `::` or called, also with only a lambda. Elsewhere, as in `Dispatchers.Default`, it may be a property and counts for the outer class.
8. Annotations are type uses, wherever they stand. They are never taken for the type they annotate. String templates (`"${a.b}"`) are resolved. Labels, named arguments, string contents and keywords give nothing.

Generics, smart casts and overloads are not resolved: an overloaded name links to the first match. An unused parameter of a generic alias is not noticed: after `typealias Id<T> = String`, `Id<User>` counts as a type of `User`. After an ambiguous call, the scanner guesses no more in that declaration.

## Acceptance criteria

- [ ] `event.order.total()` in the fixture links to `Order.total()`.
- [ ] An `it.name` that matches members of two used types gives no edge, even if a property type of the class has it, too.
- [ ] After `typealias Bar = Foo` and `fun Bar.ext()`, `ext()` on a `Foo` and on a `Bar` links to the extension.
- [ ] After `typealias Doc = java.io.File` and `fun Doc.ext()`, `ext()` on a `Doc` links to the extension. On a `File` it does so only in a file that imports `ext` by name.
- [ ] A parameter hidden by a local of the same name in a block is itself again after the block.
- [ ] With an extension on `Map.Entry`, a call of that name on a `Map` gives no edge to it.

## Hierarchy

- **Parent:** [[FR-004-analyse-kotlin-by-name]]
- **Children:** none.
