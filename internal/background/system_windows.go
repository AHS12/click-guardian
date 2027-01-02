package background

import (
	"time"

	"github.com/juju/mutex/v2"
	"golang.org/x/sys/windows"

	"click-guardian/internal/config"
	"click-guardian/internal/ipc"
	"click-guardian/pkg/platform"
)

const permissionHelp = "Windows did not allow the mouse to be filtered"

const passwordHelp = "" // no password is asked for

var procAllowSetForegroundWindow = windows.NewLazySystemDLL("user32.dll").NewProc("AllowSetForegroundWindow")

// allowForeground lets the window come to the front, which Windows only grants the
// program the user just clicked on: this one.
func allowForeground(pid int) { procAllowSetForegroundWindow.Call(uintptr(pid)) }

func askPermission() error { return nil }

func requestPermission(bool) {}

type realClock struct{}

func (realClock) After(d time.Duration) <-chan time.Time { return time.After(d) }
func (realClock) Now() time.Time                         { return time.Now() }

// keepOutV1 takes the mutex that version 1 holds while it runs, so the two never filter
// the mouse at the same time. It is held until the program ends.
func keepOutV1(quiet bool) error {
	if config.Dir != "" {
		return nil
	}
	_, err := mutex.Acquire(mutex.Spec{
		Name: "click-guardian-single-instance", Clock: realClock{},
		Delay: 100 * time.Millisecond, Timeout: 3 * time.Second,
	})
	if err != nil {
		if !quiet {
			platform.ShowMessageBox("Click Guardian", "An older version of Click Guardian is running.\n\n"+
				"Quit it from its tray icon, then open Click Guardian again.")
		}
		return ipc.ErrRunning
	}
	return nil
}
