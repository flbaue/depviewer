package cli

import (
	"cmp"
	"io"
	"path/filepath"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/toolchain"
)

// checkViewer reads what the viewer needs besides the model: the architecture file and the template.
func (o *options) checkViewer(res toolchain.Resources) error {
	if !o.internal { // check and query read the file themselves
		if err := o.loadArchitecture(); err != nil {
			return err
		}
	}
	if isJSON(o.out) {
		return nil
	}
	_, err := o.templatePath(res)
	return err
}

// loadArchitecture reads the architecture file a scan shows: --rules, else architecture.json in the first
// folder, which may be missing. An invalid one ends the scan as it ends check, whatever the output
// (spec/wiki/functional-requirements/FR-157-show-the-architecture-on-every-scan.md).
func (o *options) loadArchitecture() error {
	file := o.rules
	if !o.hasRules {
		file = cmp.Or(o.inputs[0], ".") + string(filepath.Separator) + "architecture.json" // as given, as check names it
		if !exists(file) {
			return nil
		}
	}
	a, err := arch.Load(file)
	if err != nil {
		return bad(err.Error())
	}
	o.shown, o.arch = a, &archExcludes{a.Excludes(), filepath.Dir(absolute(file))}
	return nil
}

// architectureHint says how to get an architecture when the viewer has none to show.
func (o *options) architectureHint(log io.Writer) {
	if o.internal || isJSON(o.out) || o.shown != nil {
		return
	}
	dir := cmp.Or(o.inputs[0], ".")
	logf(log, "note: no architecture.json in %s, so the viewer shows no groups or rules; try some with: depviewer edit %s", dir, dir)
}

// viewsJSON is what the viewer embeds of the architecture file: its views resolved against the model, with
// their violations, as check --out embeds them. ok is false without a file.
func (o *options) viewsJSON(modelJSON string) (views string, ok bool, err error) {
	if o.shown == nil {
		return "", false, nil
	}
	views, err = arch.ResolvedViews(o.shown, modelJSON)
	return views, err == nil, err
}
