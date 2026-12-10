package nested

import "example.com/util"

// Nested belongs to its own module, not to example.com/shop (FR-110). No go.work joins it with
// example.com/util, so its import of util gives an external, as go build sees it (FR-053).
func Nested() string { return util.Format(1) }
