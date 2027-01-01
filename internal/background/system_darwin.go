package background

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	"click-guardian/internal/config"
	"click-guardian/internal/hooks"
)

const permissionHelp = "Allow Click Guardian Background in System Settings > Privacy & Security > Accessibility. " +
	"Protection starts once you have. If it is on already, remove it from the list and press Start Protection again."

const passwordHelp = "" // no password: requestPermission shows the system's own request

func allowForeground(int) {}

func keepOutV1(bool) error { return nil } // it was for Windows only

func askPermission() error { return nil }

// requestPermission shows the system's request. With renew it first removes what is in the
// list: an entry from before an update looks turned on but doesn't count for this version,
// and macOS doesn't replace it. That is only for when the user has just pressed Start, as
// at sign-in the system may not be ready to say that a good entry counts.
func requestPermission(renew bool) {
	if renew && config.Dir == "" && inBundle() {
		// Up to 2.0.1 macOS could list the permission under the window's name
		for _, id := range []string{"io.github.ahs12.click-guardian.background", "io.github.ahs12.click-guardian"} {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if out, err := exec.CommandContext(ctx, "/usr/bin/tccutil", "reset", "Accessibility", id).CombinedOutput(); err != nil {
				reportCrash("could not remove the old permission of " + id + ": " + err.Error() + " " + strings.TrimSpace(string(out)))
			}
			cancel()
		}
	}
	hooks.AskPermission()
}

// inBundle is false for a build that is being tried out, which has no permission of its own.
func inBundle() bool {
	exe, err := os.Executable()
	return err == nil && strings.Contains(exe, ".app/Contents/MacOS/")
}
