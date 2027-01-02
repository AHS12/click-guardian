// Package supervise starts the background program when the user signs in and starts it
// again if it crashes, using what each system has for this: Task Scheduler on Windows,
// a launchd agent on macOS and a systemd user service on Linux.
package supervise

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"click-guardian/internal/config"
)

// Flag is passed to the background program when the system starts it.
const Flag = "--supervised"

// BackgroundCommand returns the command that runs the background program. It is installed
// beside the window's program.
func BackgroundCommand() ([]string, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	if image := appImage(); image != "" {
		return []string{image, "--background"}, nil
	}
	dir := filepath.Dir(exe)
	switch runtime.GOOS {
	case "windows":
		return []string{filepath.Join(dir, "click-guardian-background.exe")}, nil
	case "darwin":
		// An app of its own inside the main one, so macOS keeps the two apart
		if app, _, ok := strings.Cut(exe, "/Contents/"); ok {
			return []string{app + "/Contents/Helpers/Click Guardian Background.app/Contents/MacOS/click-guardian-background"}, nil
		}
	}
	return []string{filepath.Join(dir, "click-guardian-background")}, nil
}

// WindowCommand returns the command that opens the window.
func WindowCommand() ([]string, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	if image := appImage(); image != "" {
		return []string{image}, nil
	}
	if runtime.GOOS == "windows" {
		return []string{filepath.Join(filepath.Dir(exe), "click-guardian.exe")}, nil
	}
	if app, _, ok := strings.Cut(exe, "/Contents/Helpers/"); ok && runtime.GOOS == "darwin" {
		return []string{app + "/Contents/MacOS/click-guardian"}, nil
	}
	return []string{filepath.Join(filepath.Dir(exe), "click-guardian")}, nil
}

// appImage returns the AppImage this program runs from, if any. Each program needs to run
// the AppImage itself: the folder it is unpacked to goes away with the one that did.
func appImage() string {
	if runtime.GOOS != "linux" {
		return ""
	}
	return os.Getenv("APPIMAGE")
}

// arguments are what the system passes to the background program.
func arguments() []string { return append([]string{Flag}, dataDir()...) }

func dataDir() []string {
	if config.Dir == "" {
		return nil
	}
	return []string{"--data-dir", config.Dir}
}

// OpenWindow starts the window's program.
func OpenWindow() error { return run(WindowCommand()) }

// Launch starts the background program, through the system if it looks after it.
func Launch() error {
	if IsEnabled() && LaunchSupervised() == nil {
		return nil
	}
	return launch()
}

// Start starts a program that carries on when this one ends.
func Start(command ...string) error { return run(command, nil) }

// LaunchSupervised has the system start the background program, which must be enabled.
func LaunchSupervised() error { return startSupervised() }

// run starts a program that carries on when this one ends.
func run(command []string, err error) error {
	if err != nil {
		return err
	}
	command = append(command, dataDir()...)
	cmd := exec.Command(command[0], command[1:]...)
	detach(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
