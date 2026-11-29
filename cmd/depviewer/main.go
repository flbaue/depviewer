// Command depviewer is the Go scanner core (spec/wiki/building-blocks/BB-016-go-scanner-core.md).
package main

import (
	"os"

	"github.com/flbaue/depviewer/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:], os.Stdout, os.Stderr))
}
