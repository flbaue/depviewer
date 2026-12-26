package cli

import (
	"os/exec"
	"runtime"
)

// openBrowser opens an address in the user's browser and waits for the program that hands it over.
func openBrowser(addr string) error {
	name, args := "xdg-open", []string{addr}
	switch runtime.GOOS {
	case "darwin":
		name = "open"
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler", addr}
	}
	cmd := exec.Command(name, args...)
	apart(cmd)
	return cmd.Run()
}
