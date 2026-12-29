---
id: ISS-215
type: issue
title: Release build downloads Kotlin compilers, supply chain vector
status: resolved
created: 2026-12-28
updated: 2026-12-29
sources: []
related: ["[[BB-016-go-scanner-core]]", "[[BB-011-jvm-extractor]]", "[[CC-010-threat-model]]"]
tags: [issue]
severity: minor
kind: risk
category: requirements
raised-by: agent
owner: "[[STK-004-maintainer]]"
resolved: 2026-12-29
---

# Release build downloads Kotlin compilers, supply chain vector

**What's unresolved.** The release build (`scripts/build-binaries.sh` → `scripts/build.sh` →
`scripts/kotlin-plugin.sh`) downloads three Kotlin compilers from GitHub releases
(`github.com/JetBrains/kotlin/releases`). SHA-256 hashes are pinned in the script, which prevents
tampering after download. But the hashes themselves live in `scripts/kotlin-plugin.sh` in the main
repository — a compromised PR that merges to `main` could change both the download URL and the
expected hash. The release workflow then builds and publishes binaries embedding code compiled by
the downloaded compiler. Should the compiler hashes be verified out-of-band?

**Affects.** [[BB-016-go-scanner-core]], [[BB-011-jvm-extractor]], [[CC-010-threat-model]].

**Context / evidence.** Found on 2026-12-28 during a security review at commit `f620853`.

In `scripts/kotlin-plugin.sh`:

```sh
compilers="2.2:2.2.0:1adb6f1a5845ba0aa5a59e412e44c8e405236b957de1a9683619f1dca3b16932
2.3:2.3.20:222ba516cdc4052ce0be9d2ec6adf3c5c64fc53156d7dd91d1f5317809431b98
2.4:2.4.0:ba1b9e6eb6ddc3275079224f2e9ea4a2b02eef7d59ce2d38404f04b22613c20a"
```

```sh
download() {
  curl -fsSL --retry 2 -o "$zip.$$" "https://github.com/JetBrains/kotlin/releases/download/v$1/kotlin-compiler-$1.zip"
  # ...
  got=$(sha "$zip")
  [ "${got%% *}" = "$2" ] || { rm -f "$zip"; echo "SHA-256 mismatch" >&2; return 1; }
}
```

The SHA-256 pinning prevents a MITM attack on the download itself. The residual risk is that the
pinned hashes are in the same repository as the build scripts — a malicious commit could update
both the URL and the hash. This requires main repository write access, which is the same trust
level as modifying the source code directly.

**Options.**
1. Accept the risk; changing the hash requires the same access as changing the source, so there is
   no privilege escalation. (Recommended.)
2. Record the compiler hashes in a separate, separately-reviewed file or in the release notes.
3. Verify the compilers against JetBrains' published checksums at build time (out-of-band
   verification).

**Resolution.** Option 1, decided on 2026-12-29: accept the risk. Changing the pinned hash requires the same main-repository write access as changing the source code directly, so there is no privilege escalation. The SHA-256 pinning prevents MITM attacks on the download itself.