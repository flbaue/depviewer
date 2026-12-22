---
id: CON-008
type: constraint
title: depviewer is open source under the AGPL
status: accepted
created: 2026-11-27
updated: 2026-12-22
sources: ["[[SRC-056-chat-go-support]]", "[[SRC-007-license]]", "[[SRC-001-vision-and-goal-of-depviewer]]", "[[SRC-047-chat-decisions-on-relicensing-under-the-agpl]]"]
related: ["[[ISS-021-go-support-is-missing-from-the-deployment-licence-and-networ]]"]
tags: [constraint]
category: legal
---

# depviewer is open source under the AGPL

**Constraint.** The code is published under the GNU Affero General Public License, version 3 or later (AGPL-3.0-or-later), copyright 2026 Florian Bauer. Contributions are licensed under the same license. Until 2026-12-05 it was MIT; no release was published under MIT.

Every HTML file depviewer writes carries a notice in its first lines that names the license, the copyright holder and the repository, and says that the license covers only the viewer code, not the dependency data and views embedded in the file.

Every release carries the `LICENSE` file next to its binaries.

**Rationale / origin.** depviewer is meant as a free alternative to commercial architecture tools ([[GOAL-001-architecture-as-code-checked-against-the-real-dependencies]]). The AGPL keeps changed versions open, also when they run as a network service. The maintainer chose plain AGPL over an extra permission for generated files.

**Impact.** Every dependency must be compatible with AGPL-3.0. The extractors' direct dependencies are compatible: the TypeScript compiler (Apache-2.0), the Dart packages `analyzer` and `path` (BSD-3-Clause) and Go’s `golang.org/x/tools` v0.53.0 (BSD-3-Clause). The release binary embeds the copy in `extractors/go/vendor/`.
