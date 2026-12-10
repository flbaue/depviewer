//go:build release

package depviewer

import "embed"

// The viewer's parts, the jvm extractor's jar (CI builds it first) and the extractors with their pinned
// dependency lists; the Go extractor as the copy scripts/build-binaries.sh makes in build/_go-extractor. Unpacked on first use by internal/bundle.
//
//go:embed viewer/*.html viewer/*.js build/depviewer.jar
//go:embed extractors/typescript/extract.mjs extractors/typescript/package.json extractors/typescript/package-lock.json
//go:embed extractors/dart/bin extractors/dart/describe_packages.json extractors/dart/pubspec.yaml extractors/dart/pubspec.lock
//go:embed build/_go-extractor
var embedded embed.FS

func init() { Files = embedded }
