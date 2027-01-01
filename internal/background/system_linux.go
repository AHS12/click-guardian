package background

import (
	"bytes"
	_ "embed"
	"fmt"
	"os/exec"
)

const permissionHelp = "Click Guardian needs permission to filter the mouse. Press Start Protection and enter your password to allow it."

// passwordHelp is logged while the system asks for the password.
const passwordHelp = "Click Guardian needs permission to filter the mouse. Enter your password to allow it."

// The packages install the same rule.
//
//go:embed 70-click-guardian.rules
var udevRule []byte

// Version 2.0.0 installed the rule under a name that made it run too early.
const installRule = `set -e
rm -f /etc/udev/rules.d/60-click-guardian.rules
cat > /etc/udev/rules.d/70-click-guardian.rules
modprobe uinput || true
udevadm control --reload
udevadm trigger --subsystem-match=input --subsystem-match=misc --action=change
`

func allowForeground(int) {}

func requestPermission(bool) {} // askPermission does it

func keepOutV1(bool) error { return nil } // it was for Windows only

// askPermission installs the udev rule, for the AppImage. The system asks for the
// password, and this waits for the answer.
func askPermission() error {
	cmd := exec.Command("pkexec", "/bin/sh", "-c", installRule)
	cmd.Stdin = bytes.NewReader(udevRule)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w %s", err, bytes.TrimSpace(out))
	}
	return nil
}
