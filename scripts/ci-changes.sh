#!/bin/sh
# Prints which CI jobs a change needs, as lines for $GITHUB_OUTPUT (.github/workflows/check.yml):
# code, go and binaries, each true or false.
#   scripts/ci-changes.sh --diff <base> <head>   the files changed between two commits
#   scripts/ci-changes.sh < paths                 changed paths, one per line; the single line ALL
#                                                 (a push to main) or no line at all needs every job
#   scripts/ci-changes.sh --self-test             the rules on known cases and on a Git repository
set -eu

classify() {
  files=$(cat)
  if [ -z "$files" ] || [ "$files" = ALL ]; then
    printf 'code=true\ngo=true\nbinaries=true\n'
    return
  fi
  # The workflows and this script change what CI runs, so they need every job.
  if printf '%s\n' "$files" | grep -Eq '^(\.github/workflows/|scripts/ci-changes\.sh$)'; then
    printf 'code=true\ngo=true\nbinaries=true\n'
    return
  fi
  # docs/roadmap.md restates the wiki. Only the step sizes reads it, which the wiki job runs too.
  echo "code=$(anyoutside '^(spec/|docs/roadmap\.md$)')"
  # The Go module gremlins mutates (QR-012), with its root files such as embed.go.
  echo "go=$(any '^(cmd/|internal/|[^/]+\.go$|go\.(mod|sum)$|\.golangci\.yml$|\.gremlins\.ya?ml$|scripts/mutation\.sh$)')"
  echo "binaries=$(anyoutside '^(spec/|docs/|test/ui/|[^/]+\.md$)')"
}
any() { printf '%s\n' "$files" | grep -Eq "$1" && echo true || echo false; }
# Both paths of a rename, unquoted, also with a quote or a backslash in the name.
changed() { git -c core.quotePath=false diff --no-renames --name-only -z "$1" "$2" | tr '\000' '\n'; }

anyoutside() { printf '%s\n' "$files" | grep -Evq "$1" && echo true || echo false; }

self_test() {
  expect() {  # expect <paths> <code go binaries>
    got=$(printf '%b' "$1" | classify | cut -d= -f2 | tr '\n' ' ')
    [ "$got" = "$2 " ] || { echo "FAIL: ci-changes.sh on '$1': $got, want $2" >&2; exit 1; }
  }
  expect 'spec/wiki/a.md\nspec/_system/log.md\n' 'false false false'
  expect 'docs/roadmap.md\n' 'false false false'
  expect 'spec/wiki/a.md\ndocs/roadmap.md\n' 'false false false'
  expect 'docs/roadmap.md\ndocs/usage.md\n' 'true false false'
  expect 'docs/roadmap.md.txt\n' 'true false false'
  expect 'spec/wiki/a.md\ndocs/usage.md\n' 'true false false'
  expect 'test/ui/a.spec.js\nREADME.md\n' 'true false false'
  expect 'viewer/10-page.html\n' 'true false true'
  expect 'internal/arch/rules.go\n' 'true true true'
  expect 'embed.go\n' 'true true true'
  expect 'docs/agents.md\nspec/raw/ingested/agents.md\n' 'true false false'
  expect '.github/workflows/check.yml\n' 'true true true'
  expect 'scripts/ci-changes.sh\n' 'true true true'
  for f in cmd/depviewer/main.go go.mod go.sum .golangci.yml .gremlins.yaml scripts/mutation.sh; do
    expect "$f\n" 'true true true'
  done
  expect 'ALL' 'true true true'
  expect '' 'true true true'
  self=$(cd "$(dirname "$0")" && pwd -P)/$(basename "$0")
  repo=$(mktemp -d)
  trap 'rm -rf "$repo"' EXIT
  (
    cd "$repo"
    # A hook's Git variables would point git at another repository.
    unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES
    export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
    git init -q && git config user.name t && git config user.email t@localhost
    mkdir -p docs internal spec/raw && echo a >docs/agents.md && echo b >'internal/a"b.go'
    git add -A && git commit -qm base
    git mv docs/agents.md spec/raw/agents.md && git commit -qm move
    [ "$(changed HEAD^ HEAD | classify | tr '\n' ' ')" = "code=true go=false binaries=false " ] ||
      { echo "FAIL: ci-changes.sh misses the old path of a rename" >&2; exit 1; }
    echo c >>'internal/a"b.go' && git commit -qam edit
    changed HEAD^ HEAD | classify | grep -qx go=true ||
      { echo "FAIL: ci-changes.sh misses a Go file with a quote in its name" >&2; exit 1; }
    [ "$(sh "$self" --diff HEAD~2 HEAD | tr '\n' ' ')" = "code=true go=true binaries=true " ] ||
      { echo "FAIL: ci-changes.sh --diff does not compare its two commits" >&2; exit 1; }
  )
  echo "ok (self-test)"
}

case "${1:-}" in
  --self-test) self_test ;;
  --diff) changed "$2" "$3" | classify ;;
  *) classify ;;
esac
