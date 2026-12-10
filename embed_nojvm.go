//go:build release && nojvm

package depviewer

import "embed"

// The files of embed.go without the jvm extractor's jar, for a build without a JDK (scripts/build.sh,
// spec/wiki/functional-requirements/FR-108-build-depviewer-from-a-clone-like-a-release.md): keep the two lists alike.
//
//go:embed viewer/*.html viewer/*.js
//go:embed extractors/typescript/extract.mjs extractors/typescript/package.json extractors/typescript/package-lock.json
//go:embed extractors/dart/bin extractors/dart/describe_packages.json extractors/dart/pubspec.yaml extractors/dart/pubspec.lock
//go:embed build/_go-extractor
var embedded embed.FS

func init() { Files = embedded }
