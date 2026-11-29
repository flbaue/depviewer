# Chat: decisions while building the first slice of the Go core

Written down by the agent on 2026-11-29, in the session that implemented FR-072, from the maintainer's answers.

1. Asked "Can we use the latest go version for our code?" and shown the cost (golangci-lint v2.15.0 built from source, contributors need Go 1.27), the maintainer answered "I want to latest go version." `go.mod` now names Go 1.27.4, the latest release on that day.
2. At the inspect after the code review, asked whether the wiki should record that policy, the maintainer chose "Amend CON-013 and QR-011 (Recommended)": CON-013 says `go.mod` names the latest Go release; QR-011 says golangci-lint is built from source with that Go, and `check.sh` skips a linter built with an older Go minor version.
3. Asked how malformed extractor JSON should be handled, where the Java core's own reader accepts inputs such as `+1`, `01`, `\q` and raw tabs in strings and words its errors differently from `encoding/json`, the maintainer chose "Intended difference (Recommended)": FR-072 gets one more intended difference, and DR-002's `encoding/json` stands.
4. Asked whether the drifted hashes of SRC-004 (AGENTS.md) and SRC-006 (CONTRIBUTING.md) may be updated, the maintainer chose "Update both (Recommended)".
5. A fresh-session review of the inspect found that the same strictness also covers a project's JSON files: a `package.json` such as `{"name": "web", "version": 01}` keeps its name in the Java core, while the Go core names the module after its folder. Asked how the Go core should handle it, the maintainer chose "Intended difference too (Recommended)": FR-072's intended difference covers project JSON files as well.
