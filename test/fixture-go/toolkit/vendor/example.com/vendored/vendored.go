// Package vendored is resolved from vendor/ without a download (FR-109, FR-112: an external
// named by its import path, because vendor/ is not part of the model).
package vendored

// Do does the vendored thing.
func Do() string { return "vendored" }
