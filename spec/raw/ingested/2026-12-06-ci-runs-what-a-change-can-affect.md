# CI runs what a change can affect

Source: chat between the maintainer and Claude Code on 2026-12-06, during PR #54, a wiki-only PR on
which CI built and tested everything.

The maintainer: "Wir sollten auch die ci check optimieren. Wiki Änderungen brauchen ja z.B. keine
binary checks etc. es sollte mehr zielorientiert sein, wenn das geht." (We should optimise the CI
check too. Wiki changes need no binary checks, for example. It should be more targeted, if possible.)

The agent's change: a first job classifies the files a pull request changes. A change only to
`spec/` runs `scripts/check.sh wiki sizes`. The full check runs for any change outside `spec/`. The
mutation tests run for a change to the Go core. The release binaries and the Windows comparison
run for a change outside `spec/`, `docs/`, `test/ui/` and the top-level Markdown files. A change to
the workflows or the classifier, and every push to `main`, runs every job.
