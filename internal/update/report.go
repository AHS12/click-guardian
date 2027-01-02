package update

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// After an update, the new window tells the helper that installed it how it went, with
// two small files in the update's folder.
const (
	startedFile = "started" // the window's process ID
	resultFile  = "result"  // "ok", or what went wrong
)

// Started says that the new window has started.
func Started() { report(startedFile, strconv.Itoa(os.Getpid())) }

// Confirm says that the new version works, or why it doesn't.
func Confirm(err error) {
	text := "ok"
	if err != nil {
		text = "error: " + err.Error()
	}
	report(resultFile, text)
}

// report writes a file in one step, so that nobody reads half of it.
func report(name, text string) {
	dir, err := folder()
	if err != nil || os.MkdirAll(dir, 0o700) != nil {
		return
	}
	path := filepath.Join(dir, name)
	if os.WriteFile(path+".new", []byte(text), 0o600) == nil {
		os.Rename(path+".new", path)
	}
}

func read(name string) string {
	dir, err := folder()
	if err != nil {
		return ""
	}
	b, _ := os.ReadFile(filepath.Join(dir, name))
	return strings.TrimSpace(string(b))
}

func forgetReport() {
	if dir, err := folder(); err == nil {
		os.Remove(filepath.Join(dir, startedFile))
		os.Remove(filepath.Join(dir, resultFile))
	}
}

// windowPID returns the new window's process ID, or 0 if it hasn't started.
func windowPID() int {
	pid, _ := strconv.Atoi(read(startedFile))
	return pid
}

// waitForReport waits for the new window to say how it went.
func waitForReport(timeout time.Duration, running func(pid int) bool) error {
	for deadline := time.Now().Add(timeout); ; time.Sleep(100 * time.Millisecond) {
		pid := windowPID()
		gone := pid != 0 && !running(pid) // looked at first, as it may report and then end
		switch result := read(resultFile); {
		case result == "ok":
			return nil
		case result != "":
			return errors.New(result)
		case gone:
			return errors.New("the new version stopped right away")
		case time.Now().After(deadline):
			return errors.New("the new version did not open in time")
		}
	}
}
