// Command click-guardian-background is the part of Click Guardian that is always running.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"click-guardian/internal/background"
	"click-guardian/internal/config"
	"click-guardian/internal/ipc"
	"click-guardian/internal/supervise"
	"click-guardian/internal/version"
)

func init() { runtime.LockOSThread() } // the tray needs the main thread on macOS

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	var o background.Options
	uninstall, closeRunning := false, false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case supervise.Flag:
			o.Supervised = true
		case "--auto-protect":
			o.Protect = true
		case "--close": // for installers
			closeRunning = true
		case "--uninstall": // for uninstallers
			uninstall = true
		case "--data-dir": // keeps a build that is being tried out apart from the installed one
			if i++; i < len(args) {
				config.Dir, _ = filepath.Abs(args[i])
			}
		case "--version", "-v":
			fmt.Println(version.GetFullVersionString())
			return 0
		}
	}
	if closeRunning || uninstall {
		background.CloseRunning()
		if uninstall && supervise.IsEnabled() {
			supervise.Disable()
		}
		return 0
	}

	release, err := background.Prepare(o)
	if errors.Is(err, ipc.ErrRunning) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer release()
	return background.Run(o)
}
