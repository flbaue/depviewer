---
id: ISS-207
type: issue
title: Object.assign with imported views can pollute the prototype
status: resolved
created: 2026-12-28
updated: 2026-12-29
sources: []
related: ["[[BB-013-viewer]]", "[[CC-010-threat-model]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-29
---

# Object.assign with imported views can pollute the prototype

**What's unresolved.** When views are imported from a file and no architecture file is embedded,
`viewer/37-header.js` does `V = Object.assign({}, data, { views: V.views, current: V.current })`
where `data` is `JSON.parse()` of the user-selected file. `JSON.parse` creates `__proto__` as an own
property, and `Object.assign` uses `[[Set]]`, which triggers the `__proto__` setter on the target —
changing its prototype instead of copying the property. Could a crafted views file pollute the
prototype of `V` and affect property lookups?

**Affects.** [[BB-013-viewer]], [[CC-010-threat-model]].

**Context / evidence.** Found on 2026-12-28 during a security review at commit `f620853`.

In [`viewer/37-header.js:104`](https://github.com/flbaue/depviewer/blob/f620853948137252c2e8fd8532d06b908f80d900/viewer/37-header.js#L104):

```javascript
if (!fileViews) { V = Object.assign({}, Array.isArray(data) ? null : data, { views: V.views, current: V.current }); firstView = data.current; }
```

`data` comes from `JSON.parse(r.result)` of a file the user picked. `JSON.parse('{"__proto__": {"polluted": true}}')`
creates an own `__proto__` property. `Object.assign({}, thatObject)` reads the `__proto__` value and
sets it on the target via the `__proto__` setter, replacing the target's prototype.

The impact depends on what properties are later read from `V` that are not own properties. `V` is
used for view management (`V.views`, `V.current`); both are set explicitly in the same `Object.assign`
call, so they shadow any polluted prototype values. No direct exploitation path was identified, but
the pattern is fragile.

**Options.**
1. Use explicit property copying instead of `Object.assign` for untrusted data:
   `V = { views: V.views, current: V.current }; for (const k of Object.keys(data)) if (k !== '__proto__' && k !== 'constructor') V[k] = data[k];`
2. Use `Object.create(null)` as the target so `__proto__` is a plain own property, not a setter.
3. Accept the risk; no exploitation path was found and the fields that matter are set explicitly.

**Resolution.** Applied on 2026-12-29 with an object spread instead of the options: it defines a field
`__proto__` as a plain field and never sets the prototype. As before, the views and the current
view of the page win over those of the file. A test showed that the old code did not
change the prototype of other objects, so this was no exploitable flaw. `test/ui/untrusted-files.spec.js`
checks that a second import keeps the views of the first.
