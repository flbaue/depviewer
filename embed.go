//go:build release && !nojvm

package depviewer

import "embed"

// The viewer's parts, the jvm extractor's jar (scripts/build.sh builds it first) and the extractors with their pinned
// dependency lists; the Go extractor as the copy scripts/build.sh makes in build/_go-extractor. Unpacked on first use by internal/bundle.
// embed_nojvm.go holds the same list without the jar: keep the two alike.
//
//go:embed viewer/*.html viewer/*.js build/depviewer.jar
//go:embed extractors/typescript/extract.mjs extractors/typescript/package.json extractors/typescript/package-lock.json
//go:embed extractors/dart/bin extractors/dart/describe_packages.json extractors/dart/pubspec.yaml extractors/dart/pubspec.lock
//go:embed build/_go-extractor
var embedded embed.FS

func init() { Files = embedded }
