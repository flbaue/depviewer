---
id: ISS-208
type: issue
title: MCP option values may start with a dash
status: resolved
created: 2026-12-28
updated: 2026-12-29
sources: []
related: ["[[BB-015-mcp-server]]", "[[BB-016-go-scanner-core]]", "[[CC-010-threat-model]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-29
---

# MCP option values may start with a dash

**What's unresolved.** The MCP server's `checkWords` in `internal/cli/mcptools.go` rejects
positional arguments (selectors, folders) that start with `-`, so they cannot be mistaken for CLI
flags. But option values (e.g. `out`, `rules`, `model`, `baseline`) are explicitly exempt:
`if mcpArgs[k].flag != "" { continue }`. Safety depends on the CLI parser always consuming the next
argument as a value, not on explicit validation. If the CLI parsing ever changes, a value like
`--help` could be interpreted as a flag. Is the reliance on parser behaviour acceptable?

**Affects.** [[BB-015-mcp-server]], [[BB-016-go-scanner-core]], [[CC-010-threat-model]].

**Context / evidence.** Found on 2026-12-28 during a security review at commit `f620853`.

In [`internal/cli/mcptools.go:200-214`](https://github.com/flbaue/depviewer/blob/f620853948137252c2e8fd8532d06b908f80d900/internal/cli/mcptools.go#L200-L214):

```go
func (t *mcpTool) checkWords(args *jsonv.Object) error {
	for _, k := range t.args() {
		if mcpArgs[k].flag != "" {
			continue // an option's value may start with "-"
		}
		for _, v := range folderWords(args.Get(k)) {
			if strings.HasPrefix(v, "-") {
				return fmt.Errorf("argument %s must not start with \"-\" (a folder: ./-x)", k)
			}
		}
	}
	return nil
}
```

Today this is safe: the CLI parser (`internal/cli/cli.go`, `option()`) sees `--rules` and consumes
the next argument as its value unconditionally, so `--rules --help` sets `rules = "--help"` rather
than triggering help. The risk is fragility, not a current exploit.

**Options.**
1. Reject option values that start with `-` too, unless the tool explicitly allows it. (Stronger
   validation; may reject legitimate values like `-` for stdin.)
2. Keep the exemption and add a comment referencing the CLI parser behaviour as the safety
   mechanism. (Documents the dependency.)
3. Accept the risk; the CLI parser is stable and the child process is the depviewer binary itself,
   not a shell.

**Resolution.** Option 2, applied on 2026-12-29: the exemption stays, and the comment on `checkWords` names
the parser it relies on. `TestOptionTakesAnyValue` in `internal/cli/mcp_test.go` fails when the
parser no longer takes the next word as the value.
