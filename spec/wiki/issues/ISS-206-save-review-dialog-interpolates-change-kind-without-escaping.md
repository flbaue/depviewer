---
id: ISS-206
type: issue
title: Save review dialog interpolates c.what without escaping
status: resolved
created: 2026-12-28
updated: 2026-12-29
sources: []
related: ["[[BB-018-edit-server]]", "[[BB-013-viewer]]", "[[CC-004-names-from-scanned-code-are-untrusted]]", "[[CC-010-threat-model]]"]
tags: [issue]
severity: minor
kind: gap
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-29
---

# Save review dialog interpolates c.what without escaping

**What's unresolved.** The `changeHtml` function in `viewer/27-save.js` interpolates `c.what` into
the legend HTML without `esc()`. The value comes from the edit server's `changeList` (in
`internal/cli/editsave.go`), which sets it from `arch.Compare` results — in practice "added",
"deleted" or "changed". But the viewer does not enforce this: a compromised or malicious server
response could inject HTML. Should `c.what` be escaped?

**Affects.** [[BB-018-edit-server]], [[BB-013-viewer]], [[CC-004-names-from-scanned-code-are-untrusted]],
[[CC-010-threat-model]].

**Context / evidence.** Found on 2026-12-28 during a security review at commit `f620853`.

In [`viewer/27-save.js:31`](https://github.com/flbaue/depviewer/blob/f620853948137252c2e8fd8532d06b908f80d900/viewer/27-save.js#L31):

```javascript
return `<fieldset data-change="${i}"><legend>${name} ${c.what}${c.view ? ` in ${esc(c.view)}` : ''}</legend>
```

`c.what` sits between `esc(c.name)` (in `name`) and `esc(c.view)` — both escaped, but `c.what`
itself is not. The server side (`internal/cli/editsave.go`, `changeList`) sets `"what"` from
`x.What` in `arch.Compare`, which produces fixed strings today. The risk is defense-in-depth: the
viewer trusts the server to send only safe values for a field it interpolates raw.

**Options.**
1. Add `esc(c.what)` in `changeHtml`. (Recommended: one-word fix, consistent with every other
   interpolation in the same template.)
2. Whitelist `c.what` against `['added', 'deleted', 'changed']` and reject anything else.
3. Accept the risk; the edit server requires the session key, so an attacker already needs that.

**Resolution.** Option 1, applied on 2026-12-29: `changeHtml` in `27-save.js` escapes `c.what` with `esc()`. No test covers it: the server sends only the fixed words of `arch.Compare`.