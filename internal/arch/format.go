package arch

import (
	"math"
	"strconv"

	"github.com/flbaue/depviewer/internal/jsonv"
	"github.com/flbaue/depviewer/internal/model"
)

// FormatProblem tells why a parsed model cannot be read because of its format, "" if it can: the viewer
// says the same (spec FR-160). A model without one is from an earlier version.
func FormatProblem(root any) string {
	m, ok := root.(*jsonv.Object)
	if !ok || !m.Has("format") {
		return ""
	}
	f, ok := m.Get("format").(float64)
	switch {
	case !ok || f < 1 || f != math.Floor(f):
		return `"format" must be a whole number from 1`
	case f > model.Format:
		return "the model has format " + jsonv.Show(f) + ", this depviewer reads up to format " + strconv.Itoa(model.Format) +
			": use a newer depviewer, or scan again with this one"
	}
	return ""
}

// DropFormatFields removes the fields of format 1 from the nodes of a model without a format, which
// has them only by chance: its keys and languages come from its names.
func DropFormatFields(root *jsonv.Object) {
	if root.Has("format") {
		return
	}
	nodes, _ := root.Get("nodes").([]any)
	for _, n := range nodes {
		if node, ok := n.(*jsonv.Object); ok {
			node.Remove("key")
			node.Remove("lang")
		}
	}
}

// keyProblem tells what is wrong with the key of a node in a model with a format, "" if nothing.
func keyProblem(node *jsonv.Object) string {
	kind, _ := node.Get("k").(string)
	if key, _ := node.Get("key").(string); key == "" && model.Key(kind, "", "", "", "") != "" {
		return ` needs a "key" that is a non-empty string`
	}
	return ""
}
