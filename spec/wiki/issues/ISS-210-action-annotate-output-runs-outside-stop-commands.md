---
id: ISS-210
type: issue
title: Action annotate output runs outside stop-commands
status: resolved
created: 2026-12-28
updated: 2026-12-29
sources: []
related: ["[[BB-016-go-scanner-core]]", "[[CC-004-names-from-scanned-code-are-untrusted]]", "[[CC-010-threat-model]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-29
---

# Action annotate output runs outside stop-commands

**What's unresolved.** In `scripts/action.sh`, the `result()` function wraps the `gaps` and `list`
JQ outputs in `::stop-commands::` … `::<token>::`, but runs the `annotate` mode *after* resuming
workflow commands. The `annotate` mode intentionally emits `::error`/`::warning` workflow commands,
and its safety rests entirely on the JQ escaping functions (`data`, `prop`) correctly neutralising
`%`, `\r`, `\n`, `:` and `,`. There is no `stop-commands` safety net if the escaping ever has a
gap. Should the annotate output also be wrapped, or is the JQ escaping sufficient?

**Affects.** [[BB-016-go-scanner-core]], [[CC-004-names-from-scanned-code-are-untrusted]],
[[CC-010-threat-model]].

**Context / evidence.** Found on 2026-12-28 during a security review at commit `f620853`.

In [`scripts/action.sh:155-165`](https://github.com/flbaue/depviewer/blob/f620853948137252c2e8fd8532d06b908f80d900/scripts/action.sh#L155-L165):

```bash
t=$(token)
echo "::stop-commands::$t"
jq -r --arg mode gaps "$JQ" "$SARIF" || st=$?
[ "$st" != 0 ] || jq -r --arg mode list "$JQ" "$SARIF" || st=$?
echo "::$t::"   # resume workflow commands
...
[ "${UPLOAD:-true}" = true ] && [ "${SKIPPED:-false}" != true ] || jq -r --arg mode annotate "$JQ" "$SARIF"
```

The JQ program escapes values:

```jq
def data: gsub("%"; "%25") | gsub("\r"; "%0D") | gsub("\n"; "%0A");
def prop: data | gsub(":"; "%3A") | gsub(","; "%2C");
```

GitHub workflow commands are line-based and start with `::`. The `data` function escapes newlines,
so a scanned name cannot inject a new line that starts with `::`. The escaping appears correct
today, but it is the only line of defense for the `annotate` path.

**Options.**
1. Accept the risk; the JQ escaping is correct and tested by the action's own review script.
2. Wrap the `annotate` output in `::stop-commands::` too, and emit annotations through a different
   mechanism (e.g. write them to `$GITHUB_STEP_SUMMARY` instead of stdout). (More robust but changes
   how annotations appear.)
3. Add a test that feeds SARIF reports with hostile names (containing `::`, newlines, `%`) through
   the `annotate` JQ program and asserts no unexpected workflow commands are emitted.

**Resolution.** Option 1, decided on 2026-12-29: the escaping is enough, and the case of option 3 was
already tested. The step `action` (`scripts/check/review.sh`) scans folders whose names hold `::` and
a line break, runs `scripts/action.sh` on the report and checks that the annotations escape them.
