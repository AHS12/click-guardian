// Package ipc connects the window to the background program: one JSON message per line,
// over a socket that only this user can reach.
package ipc

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"click-guardian/internal/config"
	"click-guardian/internal/hooks"
	"click-guardian/internal/logger"
)

// Status is what protection is doing.
type Status string

const (
	Stopped Status = "stopped"
	Waiting Status = "waiting" // for permission
	Active  Status = "active"
	Failed  Status = "failed" // asked to start, but could not
)

// State is everything the window shows. The background program sends it whole whenever
// something in it changes.
type State struct {
	Version   string              `json:"version"`
	Status    Status              `json:"status"`
	Supported bool                `json:"supported"`
	Blocked   int                 `json:"blocked"`
	Config    config.Config       `json:"config"`
	AutoStart bool                `json:"auto_start"`
	Buttons   []hooks.MouseButton `json:"buttons"`
	Log       []logger.Entry      `json:"log"`
}

// Event is something the window has to do at once.
type Event string

const (
	Show        Event = "show"         // come to the front
	Quit        Event = "quit"         // the app is quitting
	AlreadyOpen Event = "already-open" // another window is open, and has been shown
)

// Command is something the window asks for.
type Command string

const (
	Hello        Command = "hello" // the first message, with the window's process ID
	Start        Command = "start"
	Stop         Command = "stop"
	SetConfig    Command = "config"
	SetAutoStart Command = "auto-start"
	ClearLog     Command = "clear-log"
	QuitApp      Command = "quit"
)

// ToWindow is a message from the background program. One of the fields is set.
type ToWindow struct {
	State *State `json:"state,omitempty"`
	Event Event  `json:"event,omitempty"`
}

// ToBackground is a message from the window.
type ToBackground struct {
	Command Command        `json:"command"`
	PID     int            `json:"pid,omitempty"`
	Config  *config.Config `json:"config,omitempty"`
	On      bool           `json:"on,omitempty"`
}

// Dir is the folder for the socket and other files that belong to this computer.
func Dir() (string, error) {
	dir := config.Dir
	if dir == "" {
		cache, err := os.UserCacheDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(cache, "ClickGuardian")
	}
	return dir, os.MkdirAll(dir, 0o700)
}

func socketPath() (string, error) {
	dir, err := Dir()
	return filepath.Join(dir, "background.sock"), err
}

// Listen opens the socket. Only the one background program may call it, as it replaces
// a socket that a crash left behind.
func Listen() (net.Listener, error) {
	path, err := socketPath()
	if err != nil {
		return nil, err
	}
	os.Remove(path)
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	os.Chmod(path, 0o600)
	return l, nil
}

// Dial connects to the background program.
func Dial() (*Conn, error) {
	path, err := socketPath()
	if err != nil {
		return nil, err
	}
	c, err := net.DialTimeout("unix", path, time.Second)
	if err != nil {
		return nil, err
	}
	return NewConn(c), nil
}

// Conn sends and receives messages. Send may be called from several goroutines.
type Conn struct {
	c  net.Conn
	r  *bufio.Reader
	mu sync.Mutex
}

// NewConn wraps an accepted connection.
func NewConn(c net.Conn) *Conn { return &Conn{c: c, r: bufio.NewReader(c)} }

// Send writes one message. It gives up on a reader that has stopped reading.
func (c *Conn) Send(message any) error {
	b, err := json.Marshal(message)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.c.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_, err = c.c.Write(append(b, '\n'))
	return err
}

// Receive waits for the next message.
func (c *Conn) Receive(message any) error {
	line, err := c.r.ReadBytes('\n')
	if err != nil {
		return err
	}
	return json.Unmarshal(line, message)
}

// Close ends the connection.
func (c *Conn) Close() error { return c.c.Close() }

// ErrRunning means another background program already runs for this user.
var ErrRunning = errors.New("already running")

// Lock makes sure only one background program runs. The system lets go of the lock when
// the program ends, however it ends. It waits for one that is just closing.
func Lock(wait time.Duration) (release func(), err error) {
	dir, err := Dir()
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, "background.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	for deadline := time.Now().Add(wait); ; time.Sleep(50 * time.Millisecond) {
		if tryLock(f) == nil {
			return func() { f.Close() }, nil
		}
		if time.Now().After(deadline) {
			f.Close()
			return nil, ErrRunning
		}
	}
}

// CloseRunning asks a running background program to quit and waits for it. No other can
// start until release is called.
func CloseRunning(wait time.Duration) (release func(), err error) {
	if conn, err := Dial(); err == nil {
		defer conn.Close()
		conn.Send(ToBackground{Command: QuitApp})
	}
	return Lock(wait)
}
