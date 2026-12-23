---
id: CON-013
type: constraint
title: The scanner core is Go with the standard library only
status: accepted
created: 2026-11-27
updated: 2026-12-23
sources: ["[[SRC-036-chat-a-go-scanner-core-and-playwright-ui-tests-for-the-viewer]]", "[[SRC-038-chat-review-decisions-on-the-go-core-rewrite-capture]]", "[[SRC-039-chat-grilling-the-direction-of-the-go-core-rewrite]]", "[[SRC-042-chat-decisions-while-building-the-first-slice-of-the-go-core]]"]
related: ["[[CON-001-the-scanner-core-needs-only-a-jdk-17]]", "[[DR-002-the-scanner-core-is-a-static-go-binary]]", "[[ISS-075-the-go-core-does-not-name-the-latest-go-release]]"]
tags: [constraint]
category: technical
---

# The scanner core is Go with the standard library only

**Constraint.** The scanner core is Go, standard library only, with no third-party modules. It builds with `go build`. `go.mod` names the latest Go release, 1.27.4 on 2026-11-29. `go vet` stays clean. CI builds release binaries for macOS, Linux and Windows on amd64 and arm64.

**Rationale / origin.** Set by the [[STK-004-maintainer|maintainer]] with [[DR-002-the-scanner-core-is-a-static-go-binary]]. Applies to all Go code from its first commit ([[FR-071-ship-the-scanner-core-as-one-go-binary]]), the release binaries from [[FR-076-build-release-binaries-for-six-platforms]] on. It replaced [[CON-001-the-scanner-core-needs-only-a-jdk-17]] when the Java core was deleted ([[FR-075-replace-the-java-core-with-the-binary]]).

**Impact.** From [[FR-075-replace-the-java-core-with-the-binary]] on, contributors need Go and a JDK ([[BB-011-jvm-extractor]] stays Java). No YAML or parser libraries, so the architecture file stays JSON ([[CON-004-the-architecture-file-is-json-and-a-superset-of-the-views-format]]).
