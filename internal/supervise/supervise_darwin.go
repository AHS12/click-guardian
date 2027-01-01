package supervise

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"

	"click-guardian/internal/config"
)

// SuccessfulExit false: started again after a crash, but not after quitting.
const agent = `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>%s
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<dict>
		<key>SuccessfulExit</key>
		<false/>
	</dict>
	<key>LimitLoadToSessionType</key>
	<string>Aqua</string>
	<key>ProcessType</key>
	<string>Interactive</string>
</dict>
</plist>
`

func label() string {
	if config.Dir != "" {
		return "io.github.ahs12.click-guardian.dev"
	}
	return "io.github.ahs12.click-guardian.background"
}

func agentPath() (string, error) {
	home, err := os.UserHomeDir()
	return filepath.Join(home, "Library", "LaunchAgents", label()+".plist"), err
}

func launchctl(args ...string) error {
	if out, err := exec.Command("/bin/launchctl", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("launchctl %s: %w: %s", args[0], err, bytes.TrimSpace(out))
	}
	return nil
}

func domain() string { return "gui/" + strconv.Itoa(os.Getuid()) }

// IsEnabled reports whether the background program starts when the user signs in.
func IsEnabled() bool {
	path, err := agentPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

// Enable starts the background program from the next sign-in on, and watches over it.
func Enable() error {
	path, err := agentPath()
	if err != nil {
		return err
	}
	command, err := BackgroundCommand()
	if err != nil {
		return err
	}
	var list strings.Builder
	for _, a := range append(command, arguments()...) {
		list.WriteString("\n\t\t<string>")
		xml.EscapeText(&list, []byte(a))
		list.WriteString("</string>")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(fmt.Sprintf(agent, label(), list.String())), 0o644)
}

// Disable undoes Enable. The program keeps running, and launchd forgets it at sign-out.
func Disable() error {
	path, err := agentPath()
	if err != nil {
		return err
	}
	return os.Remove(path)
}

// Running and Quitting have nothing to do: launchd goes by how the program ends.
func Running() error  { return nil }
func Quitting() error { return nil }

// Heartbeat is for systemd. On macOS the program ends itself when it stops working.
func Heartbeat() {}

func startSupervised() error {
	path, err := agentPath()
	if err != nil {
		return err
	}
	launchctl("bootstrap", domain(), path) // fails if it is loaded already, which is fine
	return launchctl("kickstart", domain()+"/"+label())
}

func launch() error {
	command, err := BackgroundCommand()
	if err != nil {
		return err
	}
	if app, _, ok := strings.Cut(command[0], ".app/Contents/MacOS/"); ok && open("-g", app+".app") == nil {
		return nil
	}
	return run(command, nil)
}

// OpenApp opens an app in front of the others.
func OpenApp(app string, options ...string) error { return open("-F", app, options...) }

// open starts an app the way Finder does. One that is started by another program asks for
// the Accessibility permission in that program's name, and so under a different name than
// when launchd starts it.
func open(how, app string, options ...string) error {
	args := append([]string{"-n", how, app, "--args"}, append(options, dataDir()...)...)
	if out, err := exec.Command("/usr/bin/open", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("open: %w: %s", err, bytes.TrimSpace(out))
	}
	return nil
}

func detach(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

// Session identifies this run of the system: after a crash the program carries on where
// it was, after a restart it starts fresh.
func Session() string {
	boot, err := unix.SysctlTimeval("kern.boottime")
	if err != nil {
		return ""
	}
	return strconv.FormatInt(boot.Sec, 10)
}

// TakeOverV1 has nothing to do: version 1 was for Windows only.
func TakeOverV1() (bool, error) { return false, nil }
