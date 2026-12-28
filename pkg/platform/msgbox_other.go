//go:build !windows

package platform

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

// ShowMessageBox shows a message in a box of the system's own, and in the terminal.
func ShowMessageBox(title, message string) {
	fmt.Fprintf(os.Stderr, "%s: %s\n", title, message)
	if runtime.GOOS == "darwin" {
		exec.Command("osascript", "-e", "on run argv", "-e", "display alert (item 1 of argv) message (item 2 of argv)", "-e", "end run", title, message).Run()
		return
	}
	if exec.Command("zenity", "--info", "--no-markup", "--title="+title, "--text="+message).Run() != nil {
		exec.Command("notify-send", title, message).Run()
	}
}
