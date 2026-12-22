#!/bin/sh
# Compare two committed scanners on the same stable, local project.
set -eu
cd "$(dirname "$0")/.."
[ "$#" = 1 ] && [ -d "$1" ] || { echo "usage: $0 <project directory relative to repo root or absolute>" >&2; exit 2; }
project=$(cd "$1" && pwd -P)
[ -z "$(git status --porcelain)" ] || { echo 'Commit the changes before comparing.' >&2; exit 1; }
git fetch origin main
head=$(git rev-parse HEAD)
base=$(git merge-base FETCH_HEAD "$head")
printf 'baseline %s\nimplementation %s\n' "$base" "$head"
[ "$base" != "$head" ] || { echo 'No implementation commits to compare.' >&2; exit 1; }
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
# Each scanner must use its own embedded extractors.
unset DEPVIEWER_HOME DEPVIEWER_JVM_EXTRACTOR
for rev in "$base" "$head"; do
  mkdir "$tmp/$rev"
  git archive -o "$tmp/source.tar" "$rev"
  tar -xf "$tmp/source.tar" -C "$tmp/$rev"
  "$tmp/$rev/scripts/build.sh"
  "$tmp/$rev/build/depviewer" -o "$tmp/$rev.json" "$project"
done
python3 -I test/checks/same_data.py json "$tmp/$base.json" "$tmp/$head.json"
