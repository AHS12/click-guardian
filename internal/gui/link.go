package gui

import (
	"errors"
	"os"
	"sync"
	"time"

	"click-guardian/internal/ipc"
	"click-guardian/internal/supervise"
	"click-guardian/internal/version"
)

// ErrAlreadyOpen means another window is open. It has been brought to the front.
var ErrAlreadyOpen = errors.New("the window is already open")

// Link is the connection to the background program. It starts the program if it isn't
// running, and connects again if it goes away.
type Link struct {
	// Messages carries what the background program says. An empty message means that
	// the connection has been gone for a while.
	Messages chan ipc.ToWindow

	mu     sync.Mutex
	conn   *ipc.Conn
	closed bool
}

// Connect waits until the background program has sent its state.
func Connect(timeout time.Duration) (*Link, ipc.State, error) {
	l := &Link{Messages: make(chan ipc.ToWindow, 16)}
	deadline := time.Now().Add(timeout)
	first, err := l.connect(deadline)
	if err != nil {
		return nil, ipc.State{}, err
	}
	go l.run()
	return l, first, nil
}

// connect tries until the deadline, starting the background program when nothing answers.
func (l *Link) connect(deadline time.Time) (ipc.State, error) {
	var launched time.Time
	restore := false // protection was on in an older version that had to be replaced
	for {
		conn, err := ipc.Dial()
		if err == nil {
			var m ipc.ToWindow
			if err = conn.Send(ipc.ToBackground{Command: ipc.Hello, PID: os.Getpid()}); err == nil {
				err = conn.Receive(&m)
			}
			switch {
			case err != nil:
			case m.Event == ipc.AlreadyOpen:
				conn.Close()
				return ipc.State{}, ErrAlreadyOpen
			case m.State == nil:
				err = errors.New("unexpected message")
			case m.State.Version != version.Version:
				// The app was updated while the old background program was running
				restore = m.State.Status == ipc.Active
				conn.Send(ipc.ToBackground{Command: ipc.QuitApp})
				err = errors.New("another version is running")
				launched = time.Time{}
			default:
				if restore {
					conn.Send(ipc.ToBackground{Command: ipc.Start})
				}
				l.mu.Lock()
				l.conn = conn
				l.mu.Unlock()
				return *m.State, nil
			}
			conn.Close()
		} else if time.Since(launched) > 5*time.Second {
			launched = time.Now()
			if e := supervise.Launch(); e != nil {
				err = e
			}
		}
		if time.Now().After(deadline) {
			return ipc.State{}, err
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (l *Link) run() {
	for {
		for {
			var m ipc.ToWindow
			if l.current().Receive(&m) != nil {
				break
			}
			l.Messages <- m
		}
		l.current().Close()
		// Gone without a word: it crashed, or handed over to a new one. A new one may be
		// on its way already.
		lost := time.AfterFunc(lostAfter, func() { l.Messages <- ipc.ToWindow{} })
		time.Sleep(300 * time.Millisecond)
		for {
			if l.isClosed() {
				return
			}
			state, err := l.connect(time.Now().Add(10 * time.Second))
			if err == nil {
				lost.Stop()
				l.Messages <- ipc.ToWindow{State: &state}
				break
			}
			if errors.Is(err, ErrAlreadyOpen) {
				l.Messages <- ipc.ToWindow{Event: ipc.Quit}
				return
			}
		}
	}
}

// Send passes a message on. Without a connection it is dropped.
func (l *Link) Send(m ipc.ToBackground) { l.current().Send(m) }

// Close ends the connection for good.
func (l *Link) Close() {
	l.mu.Lock()
	l.closed = true
	l.mu.Unlock()
	l.current().Close()
}

func (l *Link) current() *ipc.Conn {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.conn
}

func (l *Link) isClosed() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.closed
}
