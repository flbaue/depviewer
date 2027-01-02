---
id: FR-163
type: functional-requirement
title: Read compiled classes over MCP
status: review
created: 2026-12-24
updated: 2027-01-02
sources: ["[[SRC-073-chat-one-option-for-compiled-classes]]"]
related: ["[[FR-070-read-dependencies-from-compiled-classes]]"]
tags: [functional-requirement]
stereotype: prose
level: requirement
parent: ["[[FR-044-let-ai-agents-query-and-check-the-architecture]]"]
building-blocks: ["[[BB-015-mcp-server]]"]
priority: Should
lane: backbone
order:
goal: []
delivery: implemented
delivery-checked: "2027-01-02T15:20:48+00:00"
---

# Read compiled classes over MCP

## Rationale

On the command line, `--classes` reads the compiled classes of a build ([[FR-070-read-dependencies-from-compiled-classes]]). The MCP tools have `classpath`, but nothing for `--classes`. An agent that passes the compiled Kotlin classes only as `classpath` gets no errors, but links to some Kotlin methods and constructors are missing, and nothing says so ([[SRC-073-chat-one-option-for-compiled-classes]]).

## Requirement

Every MCP tool with the option `classpath` also has the option `classes` ([[FR-047-serve-scan-query-and-check-over-mcp]]). It means the same as `--classes` on the command line and is off by default.

Before [[FR-052-analyse-kotlin-with-the-kotlin-compiler]] was delivered, Java code next to Kotlin needed `classes` together with `classpath`, as on the command line ([[FR-148-say-how-to-complete-a-scan]]).

## Acceptance criteria

- [x] Each MCP tool with `classpath` accepts `classes`.
- [x] On a built project with Java next to Kotlin, the MCP `check` with `classes` and `classpath` returns the same report as `check --classes --cp <folders> --format json`.
- [x] If this is built before [[FR-052-analyse-kotlin-with-the-kotlin-compiler]]: on such a project, an MCP query with both options finds a call from Java to a Kotlin method with a parameter that it does not find with `classpath` alone.

## Hierarchy

- **Parent:** [[FR-044-let-ai-agents-query-and-check-the-architecture]]
- **Children:** none.
