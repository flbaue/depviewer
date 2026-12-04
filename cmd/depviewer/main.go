// Command depviewer is the Go scanner core (spec/wiki/building-blocks/BB-016-go-scanner-core.md).
package main

import (
	"os"

	"github.com/flbaue/depviewer"
	"github.com/flbaue/depviewer/internal/cli"
)

func main() {
	cli.Embedded = depviewer.Files
	os.Exit(cli.Main(os.Args[1:], os.Stdout, os.Stderr))
}
