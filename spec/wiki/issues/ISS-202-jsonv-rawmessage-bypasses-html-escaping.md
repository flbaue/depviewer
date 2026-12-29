---
id: ISS-202
type: issue
title: jsonv.RawMessage bypasses HTML escaping, footgun for viewer data
status: resolved
created: 2026-12-28
updated: 2026-12-29
sources: []
related: ["[[BB-016-go-scanner-core]]", "[[CC-004-names-from-scanned-code-are-untrusted]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-29
---

# jsonv.RawMessage bypasses HTML escaping, footgun for viewer data

**What's unresolved.** The JSON writer `internal/jsonv` writes `json.RawMessage` values without escaping `<`, `>` and `&`. The comment says this is only for MCP request ids and never for viewer data. But `json.RawMessage` is a standard library type: any code that puts viewer-bound data into a `json.RawMessage` would have it written unescaped into the HTML `<script>` element, allowing a scanned name to close the script tag. Is the risk acceptable, or should the type be restricted?

**Affects.** [[BB-016-go-scanner-core]], [[CC-004-names-from-scanned-code-are-untrusted]].

**Context / evidence.** Reviewed on 2026-12-28 at commit `f620853`.

In [`internal/jsonv/jsonv.go:175-176`](https://github.com/flbaue/depviewer/blob/f620853948137252c2e8fd8532d06b908f80d900/internal/jsonv/jsonv.go#L175-L176):

```go
case json.RawMessage: // JSON text kept as it was read, such as a number beyond float64
	b.Write(v) // not escaped for a <script>: only the MCP server's request ids, never the viewer's data
```

The invariant ([[CC-004-names-from-scanned-code-are-untrusted]]) is that everything inserted into the viewer's `<script>` goes through `jsonv.JS`, which escapes `<`, `>` and `&`. The `json.RawMessage` case is an exception to that invariant. It is correct today because only `rawID` in `internal/cli/mcp.go` produces a `json.RawMessage`, and those ids never reach the viewer. But the type is not restricted: nothing prevents a future code path from putting model data into a `json.RawMessage`.

**Options.**
1. Introduce a private type (e.g. `type RawID string`) instead of reusing `json.RawMessage`, so only the MCP server can produce one. (Recommended: makes the exception explicit and hard to misuse.)
2. Keep `json.RawMessage` and add a test that asserts no model data ever flows through it.
3. Accept the risk and keep the comment as the only guard.

**Resolution.** Option 1, applied on 2026-12-29: a type of its own, `jsonv.RawID`, replaces `json.RawMessage` for MCP request ids. The writer handles `RawID` (unescaped) and panics on `json.RawMessage`, so no viewer-bound data can take the unescaped path by accident. Tests `TestWriteRawID` and `TestWriteRejectsRawMessage` in `internal/jsonv/jsonv_test.go`.