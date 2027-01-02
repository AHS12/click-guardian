package supervise

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"click-guardian/internal/config"
)

// KillMode=process, because the window is started by the service and may outlive it.
const unit = `[Unit]
Description=Click Guardian, protection against accidental double clicks
StartLimitIntervalSec=60
StartLimitBurst=10

[Service]
Type=notify
ExecStart=%s
Restart=on-failure
RestartSec=1
WatchdogSec=30
KillMode=process

[Install]
WantedBy=default.target
`

func unitName() string {
	if config.Dir != "" {
		return "click-guardian-dev.service"
	}
	return "click-guardian.service"
}

func systemctl(args ...string) error {
	if out, err := exec.Command("systemctl", append([]string{"--user"}, args...)...).CombinedOutput(); err != nil {
		return fmt.Errorf("systemctl %s: %w: %s", args[0], err, bytes.TrimSpace(out))
	}
	return nil
}

func unitPath() (string, error) {
	dir, err := os.UserConfigDir()
	return filepath.Join(dir, "systemd", "user", unitName()), err
}

// IsEnabled reports whether the background program starts when the user signs in.
func IsEnabled() bool { return systemctl("is-enabled", "--quiet", unitName()) == nil }

// Enable starts the background program from the next sign-in on, and watches over it.
func Enable() error {
	path, err := unitPath()
	if err != nil {
		return err
	}
	command, err := BackgroundCommand()
	if err != nil {
		return err
	}
	command = append(command, arguments()...)
	for i, c := range command {
		command[i] = `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, `%`, `%%`, `$`, `$$`).Replace(c) + `"`
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(fmt.Sprintf(unit, strings.Join(command, " "))), 0o644); err != nil {
		return err
	}
	if err := systemctl("daemon-reload"); err != nil {
		return err
	}
	return systemctl("enable", unitName())
}

// Disable undoes Enable. The program keeps running.
func Disable() error {
	if err := systemctl("disable", unitName()); err != nil {
		return err
	}
	path, err := unitPath()
	if err != nil {
		return err
	}
	return os.Remove(path)
}

// Running tells systemd that the program has started. A program that ends without an
// error isn't started again, so Quitting has nothing to do.
func Running() error  { return notify("READY=1") }
func Quitting() error { return nil }

// Heartbeat tells systemd the program still works. Without it, systemd restarts it.
func Heartbeat() { notify("WATCHDOG=1") }

func notify(message string) error {
	address := os.Getenv("NOTIFY_SOCKET")
	if address == "" {
		return nil
	}
	c, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: address, Net: "unixgram"})
	if err != nil {
		return err
	}
	defer c.Close()
	_, err = c.Write([]byte(message))
	return err
}

func startSupervised() error { return systemctl("start", "--no-block", unitName()) }

func launch() error { return run(BackgroundCommand()) }

func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		// The service may have started before the desktop did
		out, _ := exec.Command("systemctl", "--user", "show-environment").Output()
		cmd.Env = os.Environ()
		for _, line := range strings.Split(string(out), "\n") {
			for _, name := range []string{"DISPLAY=", "WAYLAND_DISPLAY=", "XAUTHORITY=", "XDG_SESSION_TYPE=", "XDG_CURRENT_DESKTOP="} {
				if strings.HasPrefix(line, name) {
					cmd.Env = append(cmd.Env, line)
				}
			}
		}
	}
	// Meant for the service alone
	if cmd.Env == nil {
		cmd.Env = os.Environ()
	}
	kept := cmd.Env[:0]
	for _, v := range cmd.Env {
		if !strings.HasPrefix(v, "NOTIFY_SOCKET=") && !strings.HasPrefix(v, "WATCHDOG_") {
			kept = append(kept, v)
		}
	}
	cmd.Env = kept
}

// Session identifies this run of the system: after a crash the program carries on where
// it was, after a restart it starts fresh.
func Session() string {
	id, _ := os.ReadFile("/proc/sys/kernel/random/boot_id")
	return strings.TrimSpace(string(id)) + "-" + os.Getenv("XDG_SESSION_ID")
}

// TakeOverV1 has nothing to do: version 1 was for Windows only.
func TakeOverV1() (bool, error) { return false, nil }
