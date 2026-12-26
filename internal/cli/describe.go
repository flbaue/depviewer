package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/flbaue/depviewer/internal/arch"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// describeOptions are the command line of depviewer describe
// (spec/wiki/functional-requirements/FR-082-describe-the-architecture-in-a-few-lines.md).
type describeOptions struct {
	rules, view, dir  string
	hasRules, hasView bool
	help              bool
}

// runDescribe prints the architecture file as short text: exit 0, or 2 on invalid input.
func runDescribe(args []string, stdout, stderr io.Writer) int {
	o, err := parseDescribe(args)
	if err == nil && o.help {
		_, _ = io.WriteString(stdout, help(describeHelp))
		return 0
	}
	var text string
	if err == nil {
		text, err = o.describe()
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "depviewer describe: "+jsonv.OneLine(err.Error()))
		return 2
	}
	_, _ = io.WriteString(stdout, text)
	return 0
}

func parseDescribe(args []string) (*describeOptions, error) {
	o := &describeOptions{}
	var dirs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			o.help = true
			return o, nil
		case a == "--rules" || a == "--view":
			if i+1 >= len(args) {
				return nil, bad(a + " needs " + map[string]string{"--rules": "a file", "--view": "a view id"}[a])
			}
			o.set(a, args[i+1])
			i++
		case strings.HasPrefix(a, "-"):
			return nil, unknownOption(a)
		default:
			dirs = append(dirs, a)
		}
	}
	if len(dirs) > 1 {
		return nil, bad("describe takes one project folder, not " + fmt.Sprint(len(dirs)))
	}
	if len(dirs) == 1 {
		o.dir = dirs[0]
	}
	return o, nil
}

func (o *describeOptions) set(a, v string) {
	if a == "--rules" {
		o.rules, o.hasRules = v, true
		return
	}
	o.view, o.hasView = v, true
}

// file is --rules, else architecture.json in the project folder (default: the current folder).
func (o *describeOptions) file() (string, error) {
	if o.hasRules {
		if o.dir != "" {
			return "", bad("describe takes either a project folder or --rules, not both")
		}
		return o.rules, nil
	}
	dir := o.dir
	if dir == "" {
		dir = "."
	}
	f := dir + string(filepath.Separator) + "architecture.json"
	if _, err := os.Stat(f); err != nil {
		return "", bad("no architecture.json in " + dir + " (pass --rules <file>)")
	}
	return f, nil
}

func (o *describeOptions) describe() (string, error) {
	file, err := o.file()
	if err != nil {
		return "", err
	}
	a, err := arch.Load(file)
	if err != nil {
		return "", bad(err.Error())
	}
	views := a.Views
	if o.hasView {
		views = nil
		for _, v := range a.Views {
			if id, ok := v.Get("id").(string); ok && id == o.view {
				views = append(views, v)
			}
		}
		if len(views) == 0 {
			return "", bad(`no view "` + o.view + `" in ` + file)
		}
	}
	return arch.Describe(file, views), nil
}
