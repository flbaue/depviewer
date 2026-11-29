#!/bin/sh
# Mutation testing of the Go core (spec/wiki/quality-requirements/QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants.md):
# gremlins mutates the whole module and runs its unit tests against each mutant. It fails below
# 80 % test efficacy (killed / (killed + lived)) or 80 % mutant coverage. CI runs it in a job of its
# own; it is slow, so scripts/check.sh does not.
#
# gremlins is installed on first use into build/tools at the version pinned here and in
# .github/workflows/check.yml, never in the core's go.mod. Run from anywhere: scripts/mutation.sh
set -eu
cd "$(dirname "$0")/.."
GREMLINS_VERSION=v0.6.0
TOOLS="$(pwd -P)/build/tools/gremlins-$GREMLINS_VERSION"
if [ ! -x "$TOOLS/gremlins" ]; then
  echo "installing gremlins $GREMLINS_VERSION into $TOOLS"
  GOBIN="$TOOLS" go install "github.com/go-gremlins/gremlins/cmd/gremlins@$GREMLINS_VERSION"
fi
"$TOOLS/gremlins" unleash --threshold-efficacy 80 --threshold-mcover 80 "$@" .
