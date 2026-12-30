#!/bin/sh
# Pushes the Homebrew formula of a release to the tap
# (spec/wiki/functional-requirements/FR-076-build-release-binaries-for-six-platforms.md):
#   TAP_TOKEN=<token> scripts/tap.sh <tag vX.Y.Z> <SHA256SUMS> <folder for the clone> [<tap repository>]
# Git asks for the token when it pushes and never stores it (ISS-214).
set -eu
tag=$1 sums=$2 clone=$3 tap=${4:-https://github.com/flbaue/homebrew-depviewer.git}
[ -n "${TAP_TOKEN:-}" ] || { echo "tap.sh: TAP_TOKEN is empty" >&2; exit 2; }
formula=$("$(dirname "$0")/formula.sh" "$tag" "$sums")
git clone -q "$tap" "$clone"
mkdir -p "$clone/Formula"
printf '%s\n' "$formula" > "$clone/Formula/depviewer.rb"
cd "$clone"
git add Formula/depviewer.rb
if git diff --cached --quiet; then echo "The tap has the formula of $tag already."; exit 0; fi
git -c user.name="github-actions[bot]" -c user.email="41898282+github-actions[bot]@users.noreply.github.com" commit -q -m "depviewer $tag"
# The empty helper first drops those of the machine, which could store the token.
# shellcheck disable=SC2016 # Git's shell reads the token from the environment.
git -c credential.helper= -c credential.helper='!f() { [ "$1" != get ] || printf "username=x-access-token\npassword=%s\n" "$TAP_TOKEN"; }; f' push -q
