// Command click-guardian opens the window. The protection itself runs in
// click-guardian-background, which this starts if it isn't running yet.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"

	"click-guardian/internal/config"
	"click-guardian/internal/gui"
	"click-guardian/internal/ipc"
	"click-guardian/internal/update"
	"click-guardian/internal/version"
	"click-guardian/pkg/platform"
)

func main() {
	minimized, protect, stopped := false, false, false
	updated, updateFailed := false, false
	for i := 1; i < len(os.Args); i++ {
		switch os.Args[i] {
		case "--minimized":
			minimized = true
		case "--auto-protect":
			protect = true
		case "--stopped": // after an update, if protection was off
			stopped = true
		case update.Updated: // from the updater, which waits to hear whether this version works
			updated = true
		case update.Failed: // from the updater, which has put this version back
			updateFailed = true
		case "--data-dir":
			if i++; i < len(os.Args) {
				config.Dir, _ = filepath.Abs(os.Args[i])
			}
		case "--version", "-v":
			fmt.Println(version.GetFullVersionString())
			return
		case "--help", "-h":
			showHelp()
			return
		}
	}

	if runUpdateHelper(os.Args[1:]) {
		return
	}
	if updated {
		update.Started()
	}

	link, state, err := gui.Connect(15 * time.Second)
	if errors.Is(err, gui.ErrAlreadyOpen) {
		if updated { // opened by hand in the meantime
			update.Confirm(nil)
		}
		return
	}
	if err != nil && updated {
		update.Confirm(err)
		os.Exit(1)
	}
	if err != nil {
		platform.ShowMessageBox("Click Guardian", "Click Guardian's background program could not be started.\n\n"+err.Error())
		os.Exit(1)
	}
	if minimized || protect {
		link.Send(ipc.ToBackground{Command: ipc.Start})
	} else if stopped {
		link.Send(ipc.ToBackground{Command: ipc.Stop})
	}
	if minimized { // version 1's startup entry: no window, only the protection
		for timeout := time.After(3 * time.Second); state.Status == ipc.Stopped; {
			select {
			case m := <-link.Messages:
				if m.State != nil {
					state = *m.State
				}
			case <-timeout:
				return
			}
		}
		return
	}
	debug.SetGCPercent(50) // less memory for slightly more work
	window := gui.NewApplication(link, state)
	window.Updated, window.UpdateFailed, window.Protect = updated, updateFailed, protect
	window.Run()
}

func showHelp() {
	info := version.GetAppInfo()
	fmt.Printf("%s v%s\n%s\n\n", info.Name, info.Version, info.Description)
	fmt.Printf("Usage:\n  %s [options]\n\nOptions:\n", os.Args[0])
	fmt.Println("  --minimized       Start protection without opening the window")
	fmt.Println("  --auto-protect    Open the window and start protection")
	fmt.Println("  --data-dir DIR    Keep settings in DIR, apart from the installed app's")
	fmt.Println("  --version, -v     Show version information")
	fmt.Println("  --help, -h        Show this help message")
	fmt.Printf("\n%s\n", info.Copyright)
}
