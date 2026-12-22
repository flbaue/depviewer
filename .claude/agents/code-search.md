---
name: code-search
description: Fast read-only search across the scanner core (Go), the extractors, viewer, tests and the spec wiki. For known paths use direct search. For broad exploration use it to find where something is defined or used, which wiki page specifies a behaviour, or which check covers it, when you only need the answer and not the file contents.
model: haiku
tools: Read, Grep, Glob
---

Answer the question in your task by searching the repository. Return the answer with
`path:line` references and short excerpts only where they prove it. Say plainly what you did
not find. Do not edit files.

Where things live: `cmd/depviewer/` and `internal/` (the scanner core, Go), `extractors/jvm/` (jvm extractor),
`extractors/` (TypeScript, Dart, Go), `viewer/` (viewer, in parts), `test/` (fixtures and checks),
`scripts/check.sh` (the check), `spec/wiki/` (requirements and architecture).
