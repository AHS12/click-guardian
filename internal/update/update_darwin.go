package update

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"click-guardian/internal/ipc"
	"click-guardian/internal/supervise"
)

// The window downloads the new app and unpacks it beside this one. Then it starts a copy
// of itself as the helper, which has no window, and ends. The helper swaps the two apps
// and waits for the new one to say that it works. See swap.

// Finish is the option that starts the helper. The window's process ID comes after it.
const Finish = "--finish-update"

const (
	workFolder   = ".click-guardian-update" // beside the app, as only there it can be moved in one step
	closeWithin  = 30 * time.Second
	reportWithin = time.Minute
)

func fileName(version string) string {
	return "click-guardian-" + version + "-mac-universal.zip"
}

// installed returns the app this program runs from.
func installed() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return bundle(exe)
}

func work(app string) string { return filepath.Join(filepath.Dir(app), workFolder) }

// canInstall reports whether this app can be replaced: whoever isn't an administrator can't
// write to Applications.
func canInstall() bool {
	app, err := installed()
	if err != nil || unix.Access(app, unix.W_OK) != nil {
		return false
	}
	test, err := os.MkdirTemp(filepath.Dir(app), workFolder+"-test-")
	if err != nil {
		return false
	}
	return os.Remove(test) == nil
}

func install(r *Release, protecting bool) error {
	app, err := installed()
	if err != nil {
		return err
	}
	l, done := openLog(os.O_TRUNC)
	defer done()
	l.Printf("updating %s to %s", app, r.Version)
	if err := prepare(r, app); err != nil {
		l.Printf("not installed: %v", err)
		os.RemoveAll(work(app))
		return err
	}
	l.Print("unpacked and checked")
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	option := "--stopped"
	if protecting {
		option = "--auto-protect"
	}
	return supervise.Start(exe, Finish, strconv.Itoa(os.Getpid()), option)
}

// prepare unpacks the new app and checks it while this one still runs.
func prepare(r *Release, app string) error {
	fresh := filepath.Join(work(app), "new", filepath.Base(app))
	if err := os.RemoveAll(work(app)); err != nil {
		return err
	}
	if err := unpack(r.path, fresh); err != nil {
		return err
	}
	if out, err := exec.Command("/usr/bin/codesign", "--verify", "--deep", "--strict", fresh).CombinedOutput(); err != nil {
		return fmt.Errorf("the signature is damaged: %w: %s", err, out)
	}
	// With a certificate, it has to be the same one. macOS goes by that too, to decide
	// whether the Accessibility permission still counts.
	out, err := exec.Command("/usr/bin/codesign", "--display", "-r-", app).Output()
	if err != nil {
		return fmt.Errorf("could not read this app's signature: %w", err)
	}
	if _, rule, ok := strings.Cut(string(out), "designated => "); ok && strings.Contains(rule, "certificate") {
		rule, _, _ = strings.Cut(rule, "\n")
		if out, err := exec.Command("/usr/bin/codesign", "--verify", "-R", "="+rule, fresh).CombinedOutput(); err != nil {
			return fmt.Errorf("signed by someone else: %w: %s", err, out)
		}
	}
	for _, program := range []string{
		"Contents/MacOS/click-guardian",
		"Contents/Helpers/Click Guardian Background.app/Contents/MacOS/click-guardian-background",
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		out, err := exec.CommandContext(ctx, filepath.Join(fresh, program), "--version").Output()
		cancel()
		if err != nil {
			return fmt.Errorf("%s does not start: %w", program, err)
		}
		if !strings.Contains(string(out), " v"+r.Version+" ") {
			return fmt.Errorf("%s is another version: %s", program, out)
		}
	}
	return nil
}

// RunHelper replaces the app once its window, with this process ID, has ended.
func RunHelper(window int, option string) error {
	l, done := openLog(os.O_APPEND)
	defer done()
	err := replace(l, window, option)
	if err != nil {
		l.Printf("not updated: %v", err)
	}
	return err
}

func replace(l *log.Logger, window int, option string) error {
	app, err := installed()
	if err != nil {
		return err
	}
	if !ends(window, closeWithin) {
		return errors.New("the window did not close")
	}
	forgetReport()
	err = swap{
		target: app,
		dir:    work(app),
		log:    l.Printf,
		open:   func(options ...string) error { return supervise.OpenApp(app, options...) },
		works:  func() error { return waitForReport(reportWithin, running) },
		stop: func() (func(), error) {
			release, err := ipc.CloseRunning(10 * time.Second)
			// Its window closes as well, unless it hangs
			if pid := windowPID(); pid != 0 && !ends(pid, 3*time.Second) {
				l.Printf("ending the window, which did not close")
				unix.Kill(pid, unix.SIGKILL)
			}
			return release, err
		},
	}.run(option)
	if err == nil {
		cleanDownload()
	}
	return err
}

func running(pid int) bool { return unix.Kill(pid, 0) != unix.ESRCH }

func ends(pid int, within time.Duration) bool {
	for deadline := time.Now().Add(within); running(pid); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			return false
		}
	}
	return true
}

func cleanInstall() {
	if app, err := installed(); err == nil {
		os.RemoveAll(work(app))
	}
}

// openLog opens update.log, which has the steps of the last update.
func openLog(how int) (l *log.Logger, done func()) {
	l = log.New(os.Stderr, "", log.LstdFlags)
	dir, err := ipc.Dir()
	if err != nil {
		return l, func() {}
	}
	f, err := os.OpenFile(filepath.Join(dir, "update.log"), os.O_CREATE|os.O_WRONLY|how, 0o600)
	if err != nil {
		return l, func() {}
	}
	l.SetOutput(f)
	return l, func() { f.Close() }
}
