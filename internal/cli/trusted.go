package cli

// What is left of --trust-project, which FR-147 removed: the message for scripts that still pass it, and
// models from before that carry "trusted".

import "github.com/flbaue/depviewer/internal/jsonv"

// unknownOption is the message for an option no command has. Scripts written for a version before FR-147
// can pass --trust-project, so it says why that one is gone.
func unknownOption(a string) error {
	if a == "--trust-project" {
		return bad(a + " is no longer needed: every scan uses the project's toolchain; leave the option out")
	}
	return bad("unknown option " + a)
}

// dropTrusted removes "trusted" from the provenance of a model from before FR-147 and tells whether it was
// there: it marked a scan with --trust-project, and every scan now does what that option allowed.
func dropTrusted(root *jsonv.Object) bool {
	entries, _ := root.Get("analysis").([]any)
	dropped := false
	for _, e := range entries {
		if a, ok := e.(*jsonv.Object); ok && a.Has("trusted") {
			a.Remove("trusted")
			dropped = true
		}
	}
	return dropped
}
