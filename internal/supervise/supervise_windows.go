package supervise

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"click-guardian/internal/config"
)

// Task Scheduler's own "restart if the task fails" does not cover a program that
// crashes. Instead the task runs every minute and does nothing while the program is
// already running. Quitting takes the repetition away until the program next starts.
const taskXML = `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>Starts Click Guardian when you sign in, and again if it stops unexpectedly.</Description>
  </RegistrationInfo>
  <Triggers>
    <LogonTrigger><UserId>%[1]s</UserId></LogonTrigger>%[2]s
  </Triggers>
  <Principals>
    <Principal id="Author">
      <UserId>%[1]s</UserId>
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>LeastPrivilege</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>4</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>%[3]s</Command>
      <Arguments>%[4]s</Arguments>
    </Exec>
  </Actions>
</Task>
`

const everyMinute = `
    <TimeTrigger>
      <Repetition><Interval>PT1M</Interval></Repetition>
      <StartBoundary>2020-01-01T00:00:00</StartBoundary>
    </TimeTrigger>`

// taskName has the user's ID in it: all users of a computer share the list of tasks.
func taskName() (name, sid string, err error) {
	u, err := user.Current()
	if err != nil {
		return "", "", err
	}
	name = "Click Guardian " + u.Uid
	if config.Dir != "" {
		name = "Click Guardian Dev"
	}
	return name, u.Uid, nil
}

func schtasks(args ...string) error {
	cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "schtasks.exe"), args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, bytes.TrimSpace(out))
	}
	return nil
}

func register(restart bool) error {
	name, sid, err := taskName()
	if err != nil {
		return err
	}
	program, err := BackgroundCommand()
	if err != nil {
		return err
	}
	args := arguments()
	for i, a := range args {
		args[i] = syscall.EscapeArg(a)
	}
	repeat := ""
	if restart {
		repeat = everyMinute
	}
	text := utf16.Encode([]rune("\ufeff" + fmt.Sprintf(taskXML, sid, repeat, escape(program[0]), escape(strings.Join(args, " ")))))

	f, err := os.CreateTemp("", "click-guardian-*.xml")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	f.Write(unsafe.Slice((*byte)(unsafe.Pointer(&text[0])), len(text)*2))
	if err := f.Close(); err != nil {
		return err
	}
	return schtasks("/create", "/tn", name, "/xml", f.Name(), "/f")
}

func escape(s string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

// IsEnabled reports whether the background program starts when the user signs in.
func IsEnabled() bool {
	name, _, err := taskName()
	return err == nil && schtasks("/query", "/tn", name) == nil
}

// Enable starts the background program from the next sign-in on, and watches over it.
func Enable() error { return register(true) }

// Disable undoes Enable. The program keeps running.
func Disable() error {
	name, _, err := taskName()
	if err != nil {
		return err
	}
	return schtasks("/delete", "/tn", name, "/f")
}

// Running and Quitting tell the system whether to start the program again if it ends.
// They are for when it is enabled.
func Running() error  { return register(true) }
func Quitting() error { return register(false) }

func startSupervised() error {
	name, _, err := taskName()
	if err != nil {
		return err
	}
	return schtasks("/run", "/tn", name)
}

func launch() error { return run(BackgroundCommand()) }

func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
}

// Heartbeat is for systemd. On Windows the program ends itself when it stops working.
func Heartbeat() {}

// Session identifies this sign-in: after a crash the program carries on where it was,
// after a new sign-in it starts fresh.
func Session() string {
	var stats struct {
		TokenID, AuthenticationID windows.LUID
		rest                      [40]byte
	}
	var n uint32
	err := windows.GetTokenInformation(windows.GetCurrentProcessToken(), windows.TokenStatistics,
		(*byte)(unsafe.Pointer(&stats)), uint32(unsafe.Sizeof(stats)), &n)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x-%x", stats.AuthenticationID.HighPart, stats.AuthenticationID.LowPart)
}

// TakeOverV1 replaces version 1's entry in the list of startup programs with ours. It
// leaves alone an entry of a version 1 that is still installed somewhere else.
func TakeOverV1() (bool, error) {
	const value = "ClickGuardian"
	key, err := registry.OpenKey(registry.CURRENT_USER, `SOFTWARE\Microsoft\Windows\CurrentVersion\Run`, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return false, nil
	}
	defer key.Close()
	command, _, err := key.GetStringValue(value)
	if err != nil {
		return false, nil
	}
	old, _, _ := strings.Cut(strings.TrimPrefix(command, `"`), `"`)
	window, err := WindowCommand()
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(old); err == nil && !strings.EqualFold(filepath.Clean(old), window[0]) {
		return false, nil
	}
	if err := Enable(); err != nil {
		return false, err
	}
	return true, key.DeleteValue(value)
}
