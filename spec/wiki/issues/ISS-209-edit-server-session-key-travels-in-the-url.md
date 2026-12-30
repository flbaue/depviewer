---
id: ISS-209
type: issue
title: Edit server session key travels in the URL
status: resolved
created: 2026-12-28
updated: 2026-12-29
sources: []
related: ["[[BB-018-edit-server]]", "[[QR-015-edit-mode-answers-only-its-own-browser-tab]]", "[[CC-010-threat-model]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-29
---

# Edit server session key travels in the URL

**What's unresolved.** `depviewer edit` prints the session address as
`http://127.0.0.1:<port>/?key=<secret>` and opens it in the browser. The secret sits in the URL
query parameter, where it can leak into browser history, bookmarks, or any tool that logs URLs.
The server also accepts the key via the `X-Depviewer-Key` header for subsequent requests. Should
the initial page load also use a non-URL mechanism, or is the exposure acceptable given the
mitigations?

**Affects.** [[BB-018-edit-server]], [[QR-015-edit-mode-answers-only-its-own-browser-tab]],
[[CC-010-threat-model]].

**Context / evidence.** Found on 2026-12-28 during a security review at commit `f620853`.

In [`internal/cli/edit.go:173`](https://github.com/flbaue/depviewer/blob/f620853948137252c2e8fd8532d06b908f80d900/internal/cli/edit.go#L173):

```go
addr := "http://" + l.Addr().String() + "/?key=" + s.Key
```

Mitigations that limit the exposure:

- The server binds to `127.0.0.1` only; no remote attacker can use a leaked key.
- `Referrer-Policy: same-origin` prevents the key leaking via `Referer` headers.
- The key is ephemeral — valid only until the `depviewer edit` process exits.
- `Host` and `Origin` validation blocks cross-origin use even with a leaked key.

The residual risk is local: another local process or user could read the URL from browser history
or process listings while the session is active.

**Options.**
1. Accept the risk; the mitigations (loopback-only, ephemeral key, Host/Origin checks) are strong.
2. Print the address without the key and require the user to copy-paste the key into a form field
   on the page. (More friction; the key still appears in the terminal.)
3. Use a fragment identifier (`#key=...`) instead of a query parameter — fragments are not sent to
   the server and do not appear in `Referer` headers. (The server would need to read the key from
   the fragment via JavaScript and switch to header-based auth immediately.)

**Resolution.** Option 1, decided on 2026-12-29: accept the risk. The mitigations are strong: the server binds to 127.0.0.1 only, the key is ephemeral (valid only until the process exits), Host and Origin validation blocks cross-origin use, and Referrer-Policy: same-origin prevents leaking via Referer headers. The residual risk is local (another local process reading browser history while the session is active), which is accepted.