package background

import (
	"bytes"
	_ "embed"
	"os/exec"

	"click-guardian/internal/logger"
)

const permissionHelp = "Click Guardian needs permission to filter the mouse. Press Start Protection and enter your password to allow it."

// The packages install the same rule.
//
//go:embed 60-click-guardian.rules
var udevRule []byte

const installRule = `set -e
cat > /etc/udev/rules.d/60-click-guardian.rules
modprobe uinput || true
udevadm control --reload
udevadm trigger --subsystem-match=input --subsystem-match=misc --action=change
`

func allowForeground(int) {}

func keepOutV1(bool) error { return nil } // it was for Windows only

// askPermission installs the udev rule, for the AppImage. The system asks for the
// password. Protection is being tried again meanwhile, so it starts by itself.
func askPermission(log *logger.Logger) {
	cmd := exec.Command("pkexec", "/bin/sh", "-c", installRule)
	cmd.Stdin = bytes.NewReader(udevRule)
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Log("❌ Permission was not set up: %v %s", err, bytes.TrimSpace(out))
	}
}
