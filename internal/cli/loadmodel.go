package cli

import (
	"io"
	"os"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// checkModel is the model check reads: its text, as the viewer embeds it, its parsed form, and the
// folders of its modules when check scanned.
type checkModel struct {
	text       string
	root       *jsonv.Object
	nodes      []any
	graph      *arch.Graph
	dirs       map[string][]string   // the folders of the modules by name, empty for --model
	plainFiles map[moduleFile]string // the files of the plain source roots, empty for --model
	paths      map[int]string        // what locate found
	cwd        string                // the current folder, for locate
}

// loadModel reads --model, or scans the project directories into a temporary model.
func (r *checkRun) loadModel(stderr io.Writer) (*checkModel, error) {
	return loadModel(r.given["model"], r.model, r.scan, r.inputs, r.template, stderr)
}

// loadModel reads the model file when given, else scans the project directories with the scan
// options into a temporary model; check and query share it.
func loadModel(given bool, file string, o options, inputs []string, template string, stderr io.Writer) (*checkModel, error) {
	if !given {
		tmp, err := scanToJSON(&o, inputs, template, stderr)
		if err != nil {
			return nil, err
		}
		defer func() { _ = os.Remove(tmp) }()
		file = tmp
	}
	text, err := readText(file)
	if err != nil {
		return nil, err
	}
	v, err := jsonv.Parse(text)
	if err != nil {
		return nil, bad(file + ": " + err.Error())
	}
	if why := arch.FormatProblem(v); why != "" { // first: another format can have another structure
		return nil, bad(file + ": " + why)
	}
	if why := arch.ModelProblem(v); why != "" {
		return nil, bad(file + ": not a depviewer model (" + why + ")")
	}
	root := v.(*jsonv.Object)
	if dropTrusted(root) {
		text = jsonv.Write(root)
	}
	arch.DropFormatFields(root)
	nodes, _ := root.Get("nodes").([]any)
	return &checkModel{text: text, root: root, nodes: nodes, graph: arch.NewGraph(root), dirs: o.dirs, plainFiles: o.plainFiles}, nil
}

// scanToJSON is scanTemp for the commands that exit 2 when the scan fails.
func scanToJSON(o *options, inputs []string, template string, stderr io.Writer) (string, error) {
	file, err := scanTemp(o, inputs, template, stderr)
	if err != nil {
		return "", bad(err.Error())
	}
	return file, nil
}

// scanTemp scans the project directories with the scan options into a temporary JSON model and
// returns it. The options then hold the places of its modules and files.
func scanTemp(o *options, inputs []string, template string, stderr io.Writer) (string, error) {
	f, err := os.CreateTemp("", "depviewer-check*.json")
	if err != nil {
		return "", fail("scan failed: " + err.Error())
	}
	_ = f.Close()
	o.inputs, o.out, o.template, o.internal = inputs, f.Name(), template, true
	if len(o.inputs) == 0 {
		o.inputs = []string{"."}
	}
	if err := scan(o, stderr); err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
