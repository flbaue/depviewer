package cli

import "strings"

// The help pages (spec/wiki/functional-requirements/FR-077-explain-each-command-in-its-help.md):
// the overview for --help, a page each for check and query. {docs}/usage.md and the like name a doc.

const scanHelp = `Usage: depviewer [options] <project-or-source-dir>...
       depviewer check [options] (<project-dir>... | --model <deps.json>)
       depviewer query <command> [options] (<project-dir>... | --model <deps.json>)
       depviewer describe [--rules <file>] [--view <id>] [<project-dir>]
       depviewer init [options] [<project-dir>]
       depviewer changes [options] [<project-dir>...]
       depviewer edit [options] [<project-dir>...]
       depviewer mcp

  Scans the code below each folder into one model and writes the viewer or the model. Finds
  src/<set>/{java,kotlin} folders (Java, Kotlin), package.json (TypeScript/JavaScript,
  needs Node.js), pubspec.yaml (Dart, needs the Dart SDK) and go.mod (Go, needs Go 1.26 or
  later). Java and Kotlin files outside every src/<set>/{java,kotlin} folder are scanned too, as
  modules named after their project folder. Languages whose toolchain is missing are skipped
  with a note; if Java and Kotlin cannot be analysed, the scan fails. Without a folder, the scan
  reads the current folder.

Commands:
  check                checks the code against the rules of an architecture file (check --help)
  query                answers dependents, dependencies, path, cycles and allowed (query --help)
  describe             prints the groups and rules of an architecture file (describe --help)
  init                 drafts an architecture file from the code (init --help)
  changes              lists what changed in the architecture file since the last commit, with the
                       violations each change adds and removes (changes --help)
  edit                 opens the project in the browser to shape its architecture (edit --help)
  mcp                  serves scan, check, describe and the queries to AI agents over MCP (mcp --help)

Options:
  -o, --out <file>     output file: .html or .htm (viewer, default deps.html) or .json (model)
  --cp <classpath>     extra classpath for resolving Java/Kotlin libraries (target/classpath.txt
                       and the jars in target/dependency, lib/ and libs/ are picked up
                       automatically)
  --classes            also read the compiled classes in target/ and build/classes/ for the
                       Java/Kotlin dependencies they hold (build first)
  --no-tests           skip test source folders
  --exclude <glob>     leave out matching files and folders, repeatable: * within one folder
                       or file name, ** across folders; relative to each scanned folder,
                       never absolute. Also read from the "exclude" list of the
                       architecture file
  --title <text>       title shown in the viewer
  --rules <file>       the architecture file whose groups, rules and violations the viewer
                       shows (default: architecture.json in the first folder, if there is
                       one); violations do not change the exit code, check fails on them
  --template <file>    viewer template (default: the parts in viewer/ of DEPVIEWER_HOME, else
                       the built-in one)
  --version            print the version
  -h, --help           print this help

Exit codes:
  0  the file was written
  1  the scan failed: a failed jvm extractor or no JDK for Java and Kotlin, no source files,
     an output file that cannot be written
  2  invalid arguments or an invalid architecture file

Docs: {docs}/quick-start.md
      {docs}/usage.md
      {docs}/languages.md
      {docs}/agents.md (for AI agents)
`

const checkHelp = `Usage: depviewer check [options] (<project-dir>... | --model <deps.json>)

  Checks the code against the rules of an architecture file. Without --model, scans the
  project folders first (default: the current folder), with the scan options below.

Options:
  --rules <file>               the architecture file (default: architecture.json in the
                               first project folder; needed with --model)
  --view <id>                  check only this view (default: every view with rules)
  --model <file>               check a model written with -o <file>.json instead of scanning
  --format text|json|sarif     the report as text (default), JSON or SARIF 2.1.0 for code
                               review; with json and sarif, messages go to stderr
  -o, --out <file>             also write the viewer (.html or .htm), with the view's groups
                               and violations embedded
  --baseline <file>            accept the violations listed in this file
  --update-baseline            write all current violations to the --baseline file and exit 0
  --before <file>              a model from before the change: each dependency of a cycle says
                               whether it is new (default: not said)
  --changed <file>             report only violations whose source is in a file listed in
                               <file>, one path per line (- reads stdin), e.g. from
                               git diff --name-only
  --fail-on error|warning|never
                               which violations fail the check (default: error)
  --allow-incomplete           accept a scan that skipped code (default: exit 2)
  --require-complete           also exit 2 when the scan has errors
  --cp <classpath>             scan option: extra classpath for Java/Kotlin libraries
  --classes                    scan option: also read the compiled classes
  --no-tests                   scan option: skip test source folders
  --exclude <glob>             scan option: leave out matching files and folders, repeatable
  --title <text>               scan option: the model's title
  -h, --help                   print this help

Exit codes:
  0  no failing violations
  1  failing violations
  2  invalid arguments, architecture file or model, or a failed scan; or the scan
     skipped code, then with the full report

Docs: {docs}/usage.md#checking-the-architecture (rules, report fields)
      {docs}/code-review.md (SARIF, --changed, the GitHub Action)
      {docs}/agents.md (the loop for AI agents)
`

const queryHelp = `Usage: depviewer query <command> [options] (<project-dir>... | --model <deps.json>)

  Answers from a scan of the project folders (default: the current folder) or from a model
  written with -o <file>.json.

Commands:
  dependents <selector>     the elements that depend on the selected ones
  dependencies <selector>   the elements the selected ones depend on
  path <a> <b>              one shortest chain of dependencies from a to b
  cycles                    the cycles, at --level package (default), file or type
  allowed <a> <b>           whether a dependency from a to b would break a rule of the
                            architecture file, and which rules with which groups

Options:
  --model <file>                  answer from this model instead of scanning
  --level module|package|file|type
                                  the level of the answer (default: the selector's level)
  --format text|json              the answer as text (default) or JSON
  --rules <file>                  the architecture file (default: architecture.json in the
                                  first project folder; needed with --model for allowed).
                                  allowed: the rules to check against; every command: the
                                  "exclude" list of folders and files to leave out
  --view <id>                     allowed: only the rules of this view (default: every view)
  --no-tests                      leave test code out, also of a model
  --exclude <glob>                scan option: leave out matching files and folders, repeatable
  --cp <classpath>                scan option: extra classpath for Java/Kotlin libraries
  --classes                       scan option: also read the compiled classes
  --title <text>                  scan option: the model's title
  -h, --help                      print this help

Selectors:
  module:<name>          modules
  package:<name>         packages (TypeScript, Dart, Go: folders, separated by /)
  path:<path>            files, by path inside their module
  type:<qualified name>  types; a TypeScript or Dart type is <path>#<Name>: type:**Name, a Go
                         type <import path>.<Name>: type:**.Name
  ext:<name>             external packages and types
  * matches within one segment, ** matches across any number of segments, none included:
  package:com.example.** selects com.example and every package below it.

  A key from a report becomes a selector:
  R:<module>                    module:<module>
  P:<module>:<package>          package:<package>
  F:<module>:<path>             path:<path>
  T:<module>:<qualified name>   type:<qualified name>
  XP:<package>, XT:<type>       ext:<package>, ext:<type>

Exit codes:
  0  an answer; allowed: either answer
  1  an empty answer: no dependent, no dependency, no path, no cycle
  2  invalid arguments, model or architecture file, a failed scan, or a selector that
     selects nothing

Docs: {docs}/usage.md#querying-dependencies (the JSON fields)
      {docs}/agents.md (the loop for AI agents)
`

const describeHelp = `Usage: depviewer describe [--rules <file>] [--view <id>] [<project-dir>]

  Prints the groups and the rules of an architecture file as short text: per view each group,
  nested in its parent, with the patterns and the number of elements assigned by hand that put
  code in it, then each rule in words. Needs no scan and no toolchain.

Options:
  --rules <file>    the architecture file (default: architecture.json in the project folder,
                    else in the current folder)
  --view <id>       describe only this view (default: every view)
  -h, --help        print this help

Exit codes:
  0  the text was printed
  2  invalid arguments or architecture file

Docs: {docs}/usage.md#describing-the-architecture
      {docs}/agents.md (the loop for AI agents)
`

const initHelp = `Usage: depviewer init [options] [<project-dir>]

  Scans the project folder (default: the current folder) and writes a draft architecture.json
  into it, as a start to edit: one group per module, or per package below the package all code
  shares when there is only one module, in an order the code follows today, with a layers rule
  over them and a no-cycles rule. Groups that depend on each other share a layer. Test code
  and libraries get no group.

Options:
  --force              overwrite an existing architecture.json; only its "exclude" list is kept
  --cp <classpath>     scan option: extra classpath for Java/Kotlin libraries
  --classes            scan option: also read the compiled classes
  --no-tests           scan option: skip test source folders
  --exclude <glob>     scan option: leave out matching files and folders, repeatable; also
                       written to the "exclude" list
  -h, --help           print this help

Exit codes:
  0  the file was written
  1  the scan failed or found no code outside tests, or the file cannot be written
  2  invalid arguments, or the file exists and --force is not given or cannot keep its
     "exclude" list

Docs: {docs}/drafting.md
`

const changesHelp = `Usage: depviewer changes [options] [<project-dir>...]

  Lists what changed in the architecture file since the last commit: one entry per view, group,
  rule and other field, with the violations it adds and removes. An entry is counted by putting
  only it back. One violation can need two changes, so the numbers do not add up to the total.

  It scans the project folders (default: the current folder), or reads a model with --model.

Options:
  --since <commit>      compare with this commit. With a branch, compare with the commit where the
                        work left it (git merge-base), e.g. --since main
  --since-file <file>   compare with this file instead. Needs no Git
  --rules <file>        the architecture file (default: architecture.json in the first folder)
  --model <file>        a model written by a scan, instead of project folders; needs --rules
  --baseline <file>     do not count the violations listed in this file
  --format <format>     text (default) or json
  --cp <classpath>      scan option: extra classpath for Java/Kotlin libraries
  --classes             scan option: also read the compiled classes
  --no-tests            scan option: skip test source folders
  --exclude <glob>      scan option: leave out matching files and folders, repeatable
  --title <text>        scan option: the model's title
  -h, --help            print this help

Exit codes:
  0  it could compare, whatever it found
  2  invalid arguments or input, a failed scan, or no commit to compare with

Docs: {docs}/architecture-changes.md
`

const editHelp = `Usage: depviewer edit [options] [<project-dir>...]

  Scans the project folders (default: the current folder) and opens the viewer in the browser,
  with the groups, rules and violations of the architecture file. Without that file you start
  with the draft init would write, or with an empty view. No start writes a file.

  The server answers only on this machine (127.0.0.1) and only the address it prints, which
  holds a key made new at each start. It runs until Ctrl+C.

  You change groups and patterns on a draft, with undo and redo. depviewer checks the rules after
  each step. Only Save writes it to the architecture file. If that changed meanwhile, you decide
  about each change first. A draft that is not saved ends with the command.

  Changes lists what differs from the last commit, such as what an agent changed. You keep or put
  back each change. --since and --since-file compare with something else, as in depviewer changes.

  Rescan scans the folders again with the same options, and the draft stays.

  With --baseline you can also accept the current violations of the saved rules. depviewer shows
  what that adds and drops before it writes the file, as check --update-baseline does.

Options:
  --rules <file>       the architecture file (default: architecture.json in the first folder);
                       it need not exist yet
  --baseline <file>    show the violations listed in this file as accepted, and write it when you
                       accept the current ones; it need not exist yet
  --since <commit>     compare with this commit, or with where your work left this branch
  --since-file <file>  compare with this file
  --port <n>           the port of the server (default: a free one), e.g. to forward it from a
                       remote machine
  --no-browser         only print the address
  --cp <classpath>     scan option: extra classpath for Java/Kotlin libraries
  --classes            scan option: also read the compiled classes
  --no-tests           scan option: skip test source folders
  --exclude <glob>     scan option: leave out matching files and folders, repeatable; also part
                       of the "exclude" list of a new architecture
  --title <text>       scan option: the model's title
  -h, --help           print this help

Exit codes:
  0  ended with Ctrl+C
  2  invalid arguments, architecture file or baseline, a port in use, or a failed scan

Docs: {docs}/edit-mode.md
`

const mcpHelp = `Usage: depviewer mcp

  Serves depviewer to AI agents over MCP (the Model Context Protocol): reads JSON-RPC messages
  on stdin, one per line, and answers on stdout. Each tool runs the command line of this binary
  and returns what it prints, so its results are those of the CLI. Paths are relative to the
  folder the server runs in.

Tools:
  scan                 scan project folders into a model (.json) or the viewer (.html)
  check                check --format json: the violations of the architecture rules
  update_baseline      check --update-baseline: record the violations there are now
  describe             the groups and rules of the architecture file
  query_dependents     query dependents --format json
  query_dependencies   query dependencies --format json
  query_path           query path --format json
  query_cycles         query cycles --format json
  is_allowed           query allowed --format json: may a planned dependency be written?
  changes              changes --format json: what changed in the architecture file since a commit
  init                 write a first architecture file that fits the code as it is

  Register it with your agent, for Claude Code: claude mcp add depviewer -- depviewer mcp

Exit codes:
  0  the client closed stdin
  2  invalid arguments

Docs: {docs}/agents.md#mcp (the tools and their arguments)
`

// docs is where the docs are: at the release's own tag, else in a clone (spec FR-077).
func docs() string {
	if Version == "" || Version == "dev" {
		return "docs"
	}
	return "https://github.com/flbaue/depviewer/blob/" + Version + "/docs"
}

// help is the page with its docs named for this build.
func help(page string) string { return strings.ReplaceAll(page, "{docs}", docs()) }
