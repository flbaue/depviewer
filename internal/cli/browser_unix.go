//go:build !windows

package cli

import (
	"os/exec"
	"syscall"
)

// apart keeps Ctrl+C in the terminal from a browser that the command starts: it ends only depviewer.
func apart(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }
