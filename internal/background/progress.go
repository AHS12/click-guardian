package background

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"time"

	"click-guardian/internal/ipc"
	"click-guardian/internal/supervise"
	"click-guardian/internal/version"
)

// supervised is whether the system started this program, and so watches over it.
var supervised bool

// progress is what a program that is started after a crash needs to carry on.
type progress struct {
	Session    string `json:"session"`
	Protecting bool   `json:"protecting"`
	Blocked    int    `json:"blocked"`
	Unexpected bool   `json:"unexpected"` // the program that wrote this meant to go on
}

func progressPath() string {
	dir, _ := ipc.Dir()
	return filepath.Join(dir, "progress.json")
}

func (app *App) saveProgress() { app.writeProgress(true) }

// saveHandover saves the progress for a program that takes over on purpose.
func (app *App) saveHandover() { app.writeProgress(false) }

func (app *App) writeProgress(unexpected bool) {
	app.savedBlocked = app.blocked()
	b, _ := json.Marshal(progress{
		Session:    supervise.Session(),
		Protecting: app.status == ipc.Active || !app.retryUntil.IsZero(),
		Blocked:    app.savedBlocked,
		Unexpected: unexpected,
	})
	// In one step, so that a crash can't leave half a file
	if temp := progressPath() + ".new"; os.WriteFile(temp, b, 0o600) == nil {
		os.Rename(temp, progressPath())
	}
}

// loadProgress returns the progress if it is from this session.
func loadProgress() (p progress, ok bool) {
	b, err := os.ReadFile(progressPath())
	if err != nil || json.Unmarshal(b, &p) != nil {
		return p, false
	}
	return p, p.Session == supervise.Session()
}

func forgetProgress() { os.Remove(progressPath()) }

func crashPath() string {
	dir, _ := ipc.Dir()
	return filepath.Join(dir, "crash.log")
}

// recordCrashes has Go write its report of a crash to a file: the program has no
// console to show it in.
func recordCrashes() {
	path := crashPath()
	if info, err := os.Stat(path); err == nil && info.Size() > 1<<20 {
		os.Remove(path)
	}
	if f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
		debug.SetCrashOutput(f, debug.CrashOptions{})
		f.Close()
	}
}

func reportCrash(text string) {
	if f, err := os.OpenFile(crashPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
		fmt.Fprintf(f, "%s version %s: %s\n", time.Now().Format(time.DateTime), version.Version, text)
		f.Close()
	}
}

func freeze() {
	reportCrash("stopped working and ended itself")
	os.Exit(ExitFrozen)
}

// Prepare gets the program ready to run on its own. It returns ipc.ErrRunning if
// another one is running already.
func Prepare(o Options) (release func(), err error) {
	supervised = o.Supervised
	wait := 500 * time.Millisecond
	if o.Supervised {
		wait = 5 * time.Second // the one that hands over to this one is still closing
	}
	if release, err = ipc.Lock(wait); err != nil {
		return nil, err
	}
	if err := keepOutV1(o.Supervised); err != nil {
		release()
		return nil, err
	}
	recordCrashes()
	return release, nil
}

// CloseRunning asks a running background program to quit and waits for it.
func CloseRunning() {
	conn, err := ipc.Dial()
	if err != nil {
		return
	}
	conn.Send(ipc.ToBackground{Command: ipc.QuitApp})
	defer conn.Close()
	if release, err := ipc.Lock(5 * time.Second); err == nil {
		release()
	}
}
