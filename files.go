// Package depviewer declares the files a release build embeds
// (spec/wiki/functional-requirements/FR-076-build-release-binaries-for-six-platforms.md).
package depviewer

import "io/fs"

// Files are the embedded files: nil in a plain build, filled by embed.go in a build with the tag release.
var Files fs.FS
