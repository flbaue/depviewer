#!/bin/sh
# Reads changed paths, one per line, on stdin and prints which CI jobs they need, as lines for
# $GITHUB_OUTPUT (.github/workflows/check.yml): code, go and binaries, each true or false.
# The single line ALL (a push to main) or no line at all needs every job.
set -eu
files=$(cat)
if [ -z "$files" ] || [ "$files" = ALL ]; then
  printf 'code=true\ngo=true\nbinaries=true\n'
  exit 0
fi
any() { printf '%s\n' "$files" | grep -Eq "$1" && echo true || echo false; }
anyoutside() { printf '%s\n' "$files" | grep -Evq "$1" && echo true || echo false; }
# The workflows and this script change what CI runs, so they need every job.
ci='^(\.github/workflows/|scripts/ci-changes\.sh$)'
if [ "$(any "$ci")" = true ]; then
  printf 'code=true\ngo=true\nbinaries=true\n'
  exit 0
fi
echo "code=$(anyoutside '^spec/')"
echo "go=$(any '^(cmd/|internal/|go\.mod$|\.golangci\.yml$|scripts/mutation\.sh$)')"
echo "binaries=$(anyoutside '^(spec/|docs/|test/ui/|[^/]+\.md$)')"
