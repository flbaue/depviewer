package cli

import (
	"os/exec"
	"syscall"
)

// apart keeps Ctrl+C in the console from a browser that the command starts: it ends only depviewer.
func apart(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}
