#!/bin/sh
# Writes the Homebrew formula of a release to stdout
# (spec/wiki/functional-requirements/FR-076-build-release-binaries-for-six-platforms.md):
#   scripts/formula.sh <tag vX.Y.Z> <SHA256SUMS>
# The release workflow commits it to the tap repository flbaue/homebrew-depviewer as Formula/depviewer.rb.
set -eu
tag=$1 sums=$2
case $tag in v[0-9]*.[0-9]*.[0-9]*) ;; *) echo "formula.sh: '$tag' is not a tag vX.Y.Z" >&2; exit 2 ;; esac
url="https://github.com/flbaue/depviewer/releases/download/$tag"
sum() {
  s=$(awk -v f="$1" '$2 == f || $2 == "*" f { print $1 }' "$sums")
  [ -n "$s" ] || { echo "formula.sh: $1 is not in $sums" >&2; exit 1; }
  echo "$s"
}
binary() {
  s=$(sum "$2") || exit 1
  printf '    %s do\n      url "%s/%s"\n      sha256 "%s"\n    end\n' "$1" "$url" "$2" "$s"
}
# Stops on a binary missing from SHA256SUMS.
mac_arm=$(binary on_arm depviewer-darwin-arm64) || exit 1
mac_intel=$(binary on_intel depviewer-darwin-amd64) || exit 1
linux_arm=$(binary on_arm depviewer-linux-arm64) || exit 1
linux_intel=$(binary on_intel depviewer-linux-amd64) || exit 1
cat <<RUBY
# Written by scripts/formula.sh in flbaue/depviewer for $tag. Do not edit by hand.
class Depviewer < Formula
  desc "Shows the dependencies of a code base as arcs next to a collapsible tree"
  homepage "https://github.com/flbaue/depviewer"
  version "${tag#v}"
  license "AGPL-3.0-or-later"

  on_macos do
$mac_arm
$mac_intel
  end

  on_linux do
$linux_arm
$linux_intel
  end

  def install
    bin.install Dir["depviewer-*"].first => "depviewer"
  end

  test do
    assert_equal "$tag", shell_output("#{bin}/depviewer --version").strip
  end
end
RUBY
