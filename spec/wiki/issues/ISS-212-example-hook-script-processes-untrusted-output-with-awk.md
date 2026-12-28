---
id: ISS-212
type: issue
title: Example hook script in docs/agents.md processes untrusted output with awk
status: resolved
created: 2026-12-28
updated: 2026-12-28
sources: []
related: ["[[BB-016-go-scanner-core]]", "[[CC-010-threat-model]]", "[[CC-004-names-from-scanned-code-are-untrusted]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-28
---

# Example hook script in docs/agents.md processes untrusted output with awk

**What's unresolved.** The example `depviewer-check.sh` hook script in `docs/agents.md` pipes
depviewer's text output through `awk` to filter violations. The output contains scanned code names
(file paths, qualified names). A user who copies this script verbatim into their project runs `awk`
on data that originates from scanned code. A crafted name containing awk metacharacters or format
strings could manipulate the filtering logic or inject output. Should the example use a safer
parsing method?

**Affects.** [[BB-016-go-scanner-core]], [[CC-010-threat-model]],
[[CC-004-names-from-scanned-code-are-untrusted]].

**Context / evidence.** Found on 2026-12-28 during a security review at commit `f620853`.

The example hook in `docs/agents.md`:

```sh
report=$(depviewer check "$@" . 2> /dev/null)
added=$(printf '%s\n' "$report" | awk '/^[^ ]/ { keep = /  (error|warning)  / && !/  baselined$/ } keep || /^ .*  new$/')
```

The `awk` program matches lines by pattern. A scanned name containing regex metacharacters could
change what matches. The output then goes to stderr and the exit code controls agent behaviour.
While `jsonv.OneLine` prevents line-break injection, the semantic content of names is not sanitised
for awk consumption.

This is an **example** script — users copy and adapt it. The risk is that the example normalises
processing untrusted output without caution.

**Options.**
1. Change the example to use `--format json` and `jq` for parsing, which handles escaping
   correctly. (Recommended: models the right pattern.)
2. Add a comment warning that the awk filter assumes well-formed input and names could contain
   metacharacters.
3. Accept the risk; the example is illustrative and users are expected to adapt it.

**Resolution.** Closed as invalid on 2026-12-28 after Codex review. The awk program and its regex
patterns are fixed strings in the script; scanned names arrive only on stdin as data and are never
evaluated as awk source, patterns, or format strings. Regex metacharacters in a name cannot change
the expressions being matched, and `printf '%s\n'` does not interpret format specifiers in the
data. The original injection claim was incorrect — no concrete input causes incorrect filtering
beyond what the fixed patterns already match.
