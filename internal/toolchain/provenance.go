package toolchain

import (
	"slices"

	"github.com/flbaue/depviewer/internal/discover"
	"github.com/flbaue/depviewer/internal/jsonv"
	"github.com/flbaue/depviewer/internal/model"
)

// provenance adds the analysis entries of a run (FR-011): one per source its modules found their
// toolchain in and language of the fragment's `languages`, else the run's language. The entries'
// errors add up to the run's (FR-119). A module without a file to scan is not named: nothing of it was analysed. found are the causes of the errors (FR-148).
func (t *Toolchain) provenance(frag *jsonv.Object, r *run, found []reported) {
	langs, ok := frag.Get("languages").([]any)
	if !ok {
		langs = []any{jsonv.NewObject()}
	}
	count := &tally{left: errorsOf(frag), counted: map[int]bool{}}
	var entries []model.Provenance
	sources, bySource := r.group(func(c *choice) string { return jsonv.Key(c.source) })
	for _, s := range sources {
		idx := bySource[s]
		entries = append(entries, t.entriesOf(langs, distinct(r.pick(idx)), r.choices[idx[0]], count)...)
	}
	if count.left > 0 { // the extractor does not say whose they are
		if len(entries) == 0 {
			entries = append(entries, t.entry(jsonv.NewObject(), []string{}, r.choices[0], 0))
		}
		entries[0].Errors += count.left
	}
	t.place(entries, found)
	t.addEntries(entries, entryNamed(langs, "kotlin"))
}

// addEntries adds the entries to the model, without the modules that have no file to scan. kotlin is the extractor's
// entry for Kotlin, whose declared versions join the provenance (FR-164).
func (t *Toolchain) addEntries(entries []model.Provenance, kotlin *jsonv.Object) {
	for _, e := range entries {
		named := len(e.Modules) > 0
		e.Modules = slices.DeleteFunc(slices.Clone(e.Modules), func(m string) bool { return t.hollow[m] })
		if e.Language == "kotlin" && len(t.kotlin) > 0 {
			e.Declared = t.declaredIn(kotlin, e.Modules)
		}
		if len(e.Modules) > 0 || !named || e.Errors > 0 {
			t.model.AddProvenance(e)
		}
	}
}

// entryNamed is the entry of `languages` for a language, an empty one if there is none.
func entryNamed(langs []any, language string) *jsonv.Object {
	for _, o := range langs {
		if a, ok := o.(*jsonv.Object); ok && a.Get("language") == language {
			return a
		}
	}
	return jsonv.NewObject()
}

// entriesOf is one entry per language for the modules mods, which found their toolchain in one source.
func (t *Toolchain) entriesOf(langs []any, mods []string, c *choice, count *tally) (entries []model.Provenance) {
	for i, o := range langs {
		a, ok := o.(*jsonv.Object)
		if !ok {
			continue
		}
		in, loaded := modulesOf(a, mods)
		errors := 0
		if len(in) > 0 || !loaded {
			errors = count.take(i, a)
		}
		if len(in) > 0 || errors > 0 {
			entries = append(entries, t.entry(a, in, c, errors))
		}
	}
	return entries
}

// maxErrors holds a run's count so low that the sum of all runs fits an int.
const maxErrors = 1_000_000_000

// errorsOf is the `errors` of a fragment or of an entry of its `languages`, held to a sane count.
func errorsOf(o *jsonv.Object) int {
	return min(max(0, jsonv.Int(o.Get("errors"))), maxErrors)
}

// tally hands a run's errors out to its entries.
type tally struct {
	left    int          // errors no entry has yet
	counted map[int]bool // entries of `languages` whose errors are handed out: several sources can share one
}

// take is the errors of the i-th entry of `languages`, at most those left: an extractor's entries
// may claim more than its run has.
func (c *tally) take(i int, a *jsonv.Object) int {
	if c.counted[i] {
		return 0
	}
	c.counted[i] = true
	n := min(errorsOf(a), c.left)
	c.left -= n
	return n
}

// modulesOf is the modules of mods an entry of `languages` names, all if it has no list. loaded is
// false for an empty list: such an entry holds the errors of modules that are not in the model.
func modulesOf(a *jsonv.Object, mods []string) (in []string, loaded bool) {
	l, ok := a.Get("modules").([]any)
	if !ok {
		return mods, true
	}
	return retain(mods, l), len(l) > 0
}

// entry is an entry of `languages`; what it leaves out comes from the run's toolchain.
func (t *Toolchain) entry(a *jsonv.Object, modules []string, c *choice, errors int) model.Provenance {
	exact := c.exact
	if a.Len() > 0 {
		exact = a.Get("exact") != false
	}
	return model.Provenance{Language: or(a.Get("language"), t.Language), Modules: modules, Tool: or(a.Get("tool"), c.tool),
		Version: or(a.Get("version"), c.version), Source: or(a.Get("source"), c.source), Exact: exact, Errors: errors,
		Extractor: c.extractor, ExtractorVersion: c.extractorVersion}
}

func or(v, def any) any {
	if v == nil {
		return def
	}
	return jsonv.Str(v)
}

func distinct(ms []*discover.Module) []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range ms {
		if !seen[m.Name] {
			seen[m.Name] = true
			out = append(out, m.Name)
		}
	}
	return out
}

func retain(names []string, keep []any) []string {
	out := []string{}
	for _, n := range names {
		for _, k := range keep {
			if k == n {
				out = append(out, n)
				break
			}
		}
	}
	return out
}
