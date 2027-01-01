package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/flbaue/depviewer/internal/edit"
	"github.com/flbaue/depviewer/internal/jsonv"
)

// editOptions are the command line of depviewer edit
// (spec/wiki/functional-requirements/FR-150-open-a-project-in-edit-mode.md): options of check, the port and
// whether to open the browser.
type editOptions struct {
	*checkOptions
	sinceOptions
	port      int
	noBrowser bool
}

// runEdit opens a project in edit mode: exit 0 when the user ended it, 2 when it could not start.
func runEdit(args []string, stdout, stderr io.Writer) int {
	o, err := parseEdit(args)
	if err == nil && o.help {
		_, _ = io.WriteString(stdout, help(editHelp))
		return 0
	}
	if err == nil {
		err = o.run(stdout, stderr)
	}
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "depviewer edit: "+jsonv.OneLine(err.Error()))
		return 2
	}
	return 0
}

// editTakes are the options edit shares with check.
var editTakes = map[string]bool{"--rules": true, "--baseline": true, "--cp": true, "-cp": true, "--classpath": true, "--classes": true,
	"--no-tests": true, "--exclude": true, "--title": true, "-h": true, "--help": true}

func parseEdit(args []string) (*editOptions, error) {
	o := &editOptions{checkOptions: &checkOptions{format: "text", failOn: "error", newBaseline: true, given: map[string]bool{}}}
	for i := 0; i < len(args); i++ {
		n, err := o.option(args, i)
		if err != nil || o.help {
			return o, err
		}
		i += n
	}
	if len(o.inputs) == 0 {
		o.inputs = []string{"."}
	}
	for _, in := range o.inputs {
		if !isDir(in) {
			return nil, bad("not a directory: " + in)
		}
	}
	return o, nil
}

// option reads the argument at i and returns how many values it took.
func (o *editOptions) option(args []string, i int) (int, error) {
	if ok, err := o.sinceOptions.option(args, i); ok || err != nil {
		return 1, err
	}
	switch a := args[i]; {
	case a == "--no-browser":
		o.noBrowser = true
		return 0, nil
	case a == "--port":
		if i+1 >= len(args) {
			return 0, bad("--port needs a port")
		}
		p, err := strconv.ParseUint(args[i+1], 10, 16)
		if err != nil {
			return 0, bad("--port must be a number from 0 to 65535")
		}
		o.port = int(p)
		return 1, nil
	case len(a) > 0 && a[0] == '-' && !editTakes[a]:
		return 0, unknownOption(a)
	}
	return o.checkOptions.option(args, i)
}

// run checks what it can before the scan, scans, and serves the app until the user ends it.
func (o *editOptions) run(stdout, stderr io.Writer) error {
	r, err := o.open()
	if err != nil {
		return err
	}
	if o.hasSince || o.hasSinceFile {
		if _, err := o.base(o.rules); err != nil {
			return err
		}
	}
	template, err := (&options{}).templatePath(resources())
	if err != nil {
		return err
	}
	l, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(o.port)))
	if err != nil {
		return bad(fmt.Sprintf("cannot listen on port %d: %s", o.port, listenReason(err)))
	}
	defer func() { _ = l.Close() }()
	m, err := r.loadModel(stderr)
	if err != nil {
		return err
	}
	app := newEditApp(r, m, template, o.sinceOptions)
	app.log = stderr
	return o.serve(l, &edit.Server{Key: edit.NewKey(), Page: app.page, Do: app.do}, stdout, stderr)
}

// open reads the architecture file and the baseline as check does. Without an architecture file, arch is nil.
func (o *editOptions) open() (*checkRun, error) {
	if !o.given["rules"] {
		o.set("--rules", o.inputs[0]+string(filepath.Separator)+"architecture.json")
	}
	there, err := fileExists("--rules", o.rules)
	if err != nil {
		return nil, err
	}
	if o.given["baseline"] {
		if _, err := fileExists("--baseline", o.baseline); err != nil {
			return nil, err
		}
	}
	if there {
		return o.prepare()
	}
	o.scan.arch = &archExcludes{} // an architecture.json that --rules does not name has no say
	r := &checkRun{checkOptions: o.checkOptions}
	return r, r.readBaseline()
}

// fileExists tells whether the file of an option exists. It fails when none could be written there either.
func fileExists(option, file string) (bool, error) {
	if file == "" { // such as an unset variable
		return false, bad(option + " needs a file name")
	}
	_, err := os.Stat(file)
	if !errors.Is(err, fs.ErrNotExist) {
		return true, nil // reading it names any other error
	}
	if _, e := os.Lstat(file); e == nil {
		return false, bad(file + " is a link to a file that cannot be read (" + reason(err) + ")")
	}
	if !isDir(filepath.Dir(file)) {
		return false, bad(file + ": no such folder")
	}
	return false, nil
}

// listenReason is the reason alone: the message names the port already.
func listenReason(err error) string {
	var se *os.SyscallError
	if errors.As(err, &se) {
		err = se.Err
	}
	return err.Error()
}

// serve prints the address, opens the browser and answers until Ctrl+C.
func (o *editOptions) serve(l net.Listener, s *edit.Server, stdout, stderr io.Writer) error {
	// Only now: until here an interrupt ends the process, and with it the scan, as in every other command.
	end := make(chan os.Signal, 1)
	signal.Notify(end, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(end)
	srv := &http.Server{Handler: s, ReadHeaderTimeout: 10 * time.Second}
	failed, browser := make(chan error, 1), make(chan error, 1)
	go func() { failed <- srv.Serve(l) }()
	addr := "http://" + l.Addr().String() + "/?key=" + s.Key
	if _, err := fmt.Fprintf(stdout, "edit mode: %s\npress Ctrl+C to end it\n", addr); err != nil {
		return err
	}
	if !o.noBrowser {
		go func() { browser <- openBrowser(addr) }()
	}
	for {
		select {
		case err := <-browser:
			if err != nil {
				logf(stderr, "note: could not open the browser (%v): open the address yourself", err)
			}
		case err := <-failed:
			return err
		case <-end:
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if srv.Shutdown(ctx) != nil {
				_ = srv.Close() // a page that is still loading does not hold up the end
			}
			return nil
		}
	}
}
