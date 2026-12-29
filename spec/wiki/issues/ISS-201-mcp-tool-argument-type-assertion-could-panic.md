---
id: ISS-201
type: issue
title: MCP tool argument type assertion could panic
status: resolved
created: 2026-12-28
updated: 2026-12-29
sources: []
related: ["[[BB-015-mcp-server]]", "[[BB-016-go-scanner-core]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-29
---

# MCP tool argument type assertion could panic

**What's unresolved.** `folderWords` in `internal/cli/mcptools.go` uses an unchecked type assertion `f.(string)` on elements of a `[]any` from the MCP request. The `checkArgs` function validates types with `hasType` before `folderWords` runs, so the assertion cannot fail today. But the assertion is unchecked: if `checkArgs` is ever refactored or bypassed, a non-string element causes a panic that crashes the MCP server. Should the assertion be made safe?

**Affects.** [[BB-015-mcp-server]], [[BB-016-go-scanner-core]].

**Context / evidence.** Reviewed on 2026-12-28 at commit `f620853`.

In [`internal/cli/mcptools.go:181`](https://github.com/flbaue/depviewer/blob/f620853948137252c2e8fd8532d06b908f80d900/internal/cli/mcptools.go#L181):

```go
func folderWords(v any) []string {
	switch v := v.(type) {
	case string:
		return []string{v}
	case []any:
		var out []string
		for _, f := range v {
			out = append(out, f.(string))  // unchecked: panics on non-string
		}
		return out
	}
	return nil
}
```

The caller `checkArgs` validates with `hasType`:

```go
if v := args.Get(k); v != nil && !hasType(v, mcpArgs[k].kind) {
    return fmt.Errorf("argument %s must be %s", k, ...)
}
```

`hasType` checks that every element of an array is a string, so the assertion is safe as long as `checkArgs` runs first. The risk is that the safety depends on call order, not on the code at the point of assertion. A future refactor that calls `folderWords` from another path, or that changes `checkArgs`, would introduce a panic.

**Options.**
1. Use a checked assertion in `folderWords`: `if s, ok := f.(string); ok { out = append(out, s) }`. (Recommended: cheap, removes the panic risk at the point of use.)
2. Keep the unchecked assertion and rely on `checkArgs` always running first. Document the dependency.
3. Change `folderWords` to return an error instead of a slice, so callers must handle the failure.

**Resolution.** Option 1, applied on 2026-12-29: `folderWords` uses a checked type assertion `if s, ok := f.(string); ok` and skips non-string elements instead of panicking. Test `TestMCPFolderWordsSafe` in `internal/cli/mcp_test.go` verifies the behaviour.