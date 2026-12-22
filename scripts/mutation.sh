#!/bin/sh
# Mutation testing of the Go core (spec/wiki/quality-requirements/QR-012-unit-tests-of-the-go-core-kill-at-least-80-percent-of-mutants.md):
# gremlins mutates the core and runs its unit tests against each mutant. It fails below 80 % test
# efficacy (killed / (killed + lived)) or 80 % mutant coverage. The limits and the folders left out
# are in .gremlins.yaml. CI runs it in a job of its own; it is slow, so scripts/check.sh does not.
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
# A mutant can loop forever while it allocates (an i++ turned into i--), and one such test process
# took 13 GB until the CI runner shut down. A memory limit per process makes it fail at once, so
# it counts as killed. Two workers keep a small machine responsive; pass --workers to change it.
ulimit -v 4000000 2>/dev/null || echo "note: no memory limit per process on this system"
# The time limit per mutant follows from a first test run. From Go's test cache that run takes no time,
# and most mutants would time out, which counts as neither killed nor lived. So no run is cached.
export GOFLAGS="${GOFLAGS:-} -count=1"
"$TOOLS/gremlins" unleash --workers 2 "$@" .
