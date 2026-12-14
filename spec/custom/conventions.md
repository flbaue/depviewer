# depviewer conventions

The spec lives in `spec/` of the depviewer repository. These rules add to
`AGENTS.md` and to the `sys42-*` skills, and win where they differ, also over
a skill's step. The reason for each is
[[CC-005-spec-first-then-test-driven]] and the repository's root `AGENTS.md`.

## Every change goes through a pull request

This replaces the delivery table of the commit policy in `AGENTS.md`. Every
change goes on a feature branch and into a PR, wiki changes included. The
human merges. You never merge your own PR. The `status` field still carries a
page's maturity, so a merge to `main` does not mean "agreed". Keep one commit
per run, plus any commits that fix review findings, so `git revert` stays
clean.

| Change | Delivery |
|--------|----------|
| New or edited `wiki/` pages at `draft` or `review`, raising or resolving an Issue | PR |
| Promoting a page to `accepted`, or demoting to `deprecated` | PR, and only the human promotes |
| Substantive edit to an `accepted` page | Set it back to `review`, in a PR |
| `AGENTS.md`, `CLAUDE.md`, `.agents/skills/`, `custom/`, `_system/` | PR |
| `raw/` | Human-owned. The human adds sources, and a capture PR may carry the source it captures |

Review of `draft` content happens in Capture's opening and closing rounds, by
status promotion and in the PR.

This holds for every skill: a `sys42-implement` verify run also goes into a PR,
never directly to `main`, and the human's confirmation in the conversation does
not replace the PR review. A commit subject takes the form the skill being run gives, for example
`Implement: FR-NNN <title>` or `Sync: method from Systems42 <commit>`.

## Every planned release ends with a tag

Each planned release on the roadmap (`kind: release`, a key that starts with `m`) ends with a new
tag `vX.Y.Z`. Only the human pushes a tag. The human pushes it once every requirement of the release, and of every other
release with the same number, is delivered. Releases with the same number share one tag, which
raises the minor version of the newest tag. The tag publishes the release binaries
([[FR-076-build-release-binaries-for-six-platforms]]). Each release's deliverable names its
planned tag, which assumes the roadmap's order and no minor tag in between. A PR that changes
that order, or a minor tag pushed in between, updates the planned tags of the releases after it. When an
implement run delivers the last open requirement of a number, its PR says that the number is
ready for its tag. A fix-only tag that raises the patch version, such as `v0.4.2`, may come
at any time and shifts no planned tag. The `shipped-` releases group what came before by topic
and have no tag of their own ([[SRC-059-chat-roadmap-by-topic-and-a-tag-per-release]]).

## IDs across parallel pull requests

An ID is never reused once it is merged to `main`. When you delete a page
instead of deprecating it, add its ID to `_system/retired-ids.md`; the
repository's check fails on a page that takes a retired ID. Two open PRs can
claim the same ID. When you assign one, the highest ID ever used includes every
remote branch: run `git fetch origin` and check the page files and
`_system/retired-ids.md` on `main` and on each `origin/*` branch
(`git ls-tree -r --name-only <branch> -- wiki` and
`git show <branch>:./_system/retired-ids.md`, run from `spec/`). When you ask for merge, and whenever the
human asks you to update the PR, update it from `main` and renumber any ID
taken in the meantime: the filename, the `id:` field, every link to it, its
`_system/index.md` entry and the source's `ingested-pages:`.
The repository's `scripts/check.sh` fails on a duplicate ID or an `id:` that
does not match its filename. CI runs it on every PR and again on `main` after
each merge.

## The log is frozen

`_system/log.md` holds the runs up to 2026-12-10. Append nothing to it: as
upstream says, the commit messages, the PR, the source record and the delivery
fields are the trail. Retired IDs are in `_system/retired-ids.md`.

## Language

Everything in the wiki is English: page text, IDs, filenames, wikilink targets,
and frontmatter keys and values. `language: en` in `_system/wiki.yaml` says so
for the dashboard and the skills.

## Acceptance criteria

A checkbox's state in the acceptance criteria means nothing: `delivery` says
whether a requirement is built, and its evidence is in the delivery PR.

## After a method sync

`new-project.sh sync` from systems42 meta overwrites `_system/scripts/`. Two
local fixes live there until upstream has them; apply them again after each
sync and keep their tests:

- `delivery.py` finds the Git top level above the vault, so it runs on `spec/`
  inside this repository (test: `test_vault_in_a_subfolder_of_the_repository`
  in `tests/test_delivery.py`). Without it, `delivery.py` exits 2 here.
- `tests/test_metamodel_lint.py` accepts the date error of Python before 3.14
  (`RDM-006-invalid-yaml-date.md: day `).

Leave out the `.obsidian/` folder a sync adds: it holds third-party plugins
([[CON-009-no-new-tooling-or-dependencies-without-the-maintainer]]).

## Implement

Run long checks such as `scripts/check.sh` in the background with their output
in a file, and read the failures, not the whole log.
