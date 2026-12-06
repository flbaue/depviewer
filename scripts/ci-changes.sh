#!/bin/sh
# Reads changed paths, one per line, on stdin and prints which CI jobs they need, as lines for
# $GITHUB_OUTPUT (.github/workflows/check.yml): code, go and binaries, each true or false.
# The single line ALL (a push to main) or no line at all needs every job.
# scripts/ci-changes.sh --self-test checks the rules on known cases.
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
  echo "code=$(anyoutside '^spec/')"
  # The Go module gremlins mutates (QR-012), with its root files such as embed.go.
  echo "go=$(any '^(cmd/|internal/|[^/]+\.go$|go\.(mod|sum)$|\.golangci\.yml$|\.gremlins\.ya?ml$|scripts/mutation\.sh$)')"
  echo "binaries=$(anyoutside '^(spec/|docs/|test/ui/|[^/]+\.md$)')"
}
any() { printf '%s\n' "$files" | grep -Eq "$1" && echo true || echo false; }
anyoutside() { printf '%s\n' "$files" | grep -Evq "$1" && echo true || echo false; }

self_test() {
  expect() {  # expect <paths> <code go binaries>
    got=$(printf '%b' "$1" | classify | cut -d= -f2 | tr '\n' ' ')
    [ "$got" = "$2 " ] || { echo "FAIL: ci-changes.sh on '$1': $got, want $2" >&2; exit 1; }
  }
  expect 'spec/wiki/a.md\nspec/_system/log.md\n' 'false false false'
  expect 'spec/wiki/a.md\ndocs/usage.md\n' 'true false false'
  expect 'test/ui/a.spec.js\nREADME.md\n' 'true false false'
  expect 'viewer/10-page.html\n' 'true false true'
  expect 'internal/arch/rules.go\n' 'true true true'
  expect 'embed.go\n' 'true true true'
  expect 'docs/agents.md\nspec/raw/ingested/agents.md\n' 'true false false'
  expect '.github/workflows/check.yml\n' 'true true true'
  expect 'ALL' 'true true true'
  expect '' 'true true true'
  echo "ok (self-test)"
}

if [ "${1:-}" = --self-test ]; then self_test; else classify; fi
