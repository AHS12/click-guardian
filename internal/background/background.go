// Package background is the part of Click Guardian that is always running: the mouse
// hook, the tray icon, the settings and the log. The window is a program of its own that
// connects to it, so that closing the window gives its memory back.
package background

import (
	"errors"
	"fmt"
	"net"
	"slices"
	"time"

	"fyne.io/systray"

	"click-guardian/internal/background/icon"
	"click-guardian/internal/config"
	"click-guardian/internal/hooks"
	"click-guardian/internal/ipc"
	"click-guardian/internal/logger"
	"click-guardian/internal/supervise"
	"click-guardian/internal/version"
)

const (
	refreshOpen   = 150 * time.Millisecond // how often a window gets news
	refreshClosed = time.Second            // how often the tray does without one

	// The program ends itself after this many checks in a row without an answer, and
	// the system starts it again.
	checkEvery  = 3 * time.Second
	checkMisses = 3

	// While permission is missing, protection is tried again until it is given.
	permissionRetry    = 3 * time.Second
	permissionPatience = 5 * time.Minute
	// Once the password is accepted, the system needs only a moment to give access.
	permissionSettles = 15 * time.Second

	// ExitFrozen is the exit code for ending a program that stopped working.
	ExitFrozen = 3
)

// App is the background program. Everything in it belongs to the goroutine in loop;
// others use do.
type App struct {
	hook   hooks.MouseHook
	log    *logger.Logger
	config *config.Config

	status        ipc.Status
	autoStart     bool
	blockedBefore int // counted before a crash
	window        *window
	sent          ipc.State // the last state sent to the window
	sentLog       uint64
	savedBlocked  int
	retryUntil    time.Time
	retryAt       time.Time
	asking        bool // the system is asking for the password
	requested     bool // the system's own request has been shown

	tasks    chan func()
	ending   chan struct{}
	exitCode int
	listener net.Listener

	toggle   *systray.MenuItem
	trayText string
}

// Options say how the program was started.
type Options struct {
	Supervised bool // by the system: at sign-in, or after a crash
	Protect    bool // start protection right away
}

// Run runs the program until the user quits, and returns its exit code. It has to be
// called on the main thread, which macOS wants for the tray.
func Run(o Options) int {
	app := &App{
		hook:   hooks.NewMouseHook(),
		config: config.LoadConfig(),
		status: ipc.Stopped,
		tasks:  make(chan func(), 16),
		ending: make(chan struct{}),
	}
	app.log = logger.NewLogger(app.config.MaxLogLines)
	app.log.Start()

	listener, err := ipc.Listen()
	if err != nil {
		reportCrash(fmt.Sprintf("could not listen for the window: %v", err))
		return 1
	}
	app.listener = listener
	go app.accept()

	systray.Run(func() {
		app.setupTray()
		go app.loop(o)
	}, nil)
	listener.Close()
	return app.exitCode
}

// do has the loop run f. It reports false if the program is ending.
func (app *App) do(f func()) bool {
	select {
	case app.tasks <- f:
		return true
	case <-app.ending:
		return false
	}
}

func (app *App) loop(o Options) {
	app.start(o)
	go app.watch()

	ticker := time.NewTicker(refreshClosed)
	defer ticker.Stop()
	saveAt := time.Now()
	for {
		select {
		case f := <-app.tasks:
			hadWindow := app.window != nil
			f()
			if has := app.window != nil; has != hadWindow {
				if has {
					ticker.Reset(refreshOpen)
				} else {
					ticker.Reset(refreshClosed)
				}
			}
		case <-ticker.C:
		case <-app.ending:
			return
		}

		now := time.Now()
		if !app.retryUntil.IsZero() && now.After(app.retryAt) {
			app.protect(false)
		}
		if now.Sub(saveAt) > 30*time.Second && app.blocked() != app.savedBlocked {
			saveAt = now
			app.saveProgress()
		}
		app.updateTray()
		app.updateWindow()
	}
}

func (app *App) start(o Options) {
	app.log.Log("Click Guardian started")
	if moved, err := supervise.TakeOverV1(); err != nil {
		app.log.Log("❌ Could not take over the startup setting of the old version: %v", err)
	} else if moved {
		app.log.Log("✅ Startup setting of the old version taken over")
	}
	app.autoStart = supervise.IsEnabled()
	if app.autoStart {
		if err := supervise.Running(); err != nil {
			app.log.Log("⚠️ Automatic restart is not available: %v", err)
		}
	}
	if !app.hook.IsSupported() {
		app.log.Log("❌ Mouse hooking not supported on this platform")
		return
	}
	app.log.Log("✅ Settings loaded: %dms delay, minimize to tray: %v", app.config.DelayMs, app.config.MinimizeToTray)

	protect := o.Protect || o.Supervised
	if p, ok := loadProgress(); ok {
		// Not a fresh start: carry on as before
		app.blockedBefore, app.savedBlocked = p.Blocked, p.Blocked
		protect = p.Protecting || o.Protect
		if p.Unexpected {
			app.log.Log("⚠️ Click Guardian stopped unexpectedly and was started again")
		}
	}
	if protect {
		app.protect(false)
	}
	app.saveProgress()
}

// protect starts protection. asked is true when the user just asked for it, which is
// the time to ask for a missing permission.
func (app *App) protect(asked bool) {
	if app.status == ipc.Active || !app.hook.IsSupported() {
		return
	}
	retrying := !app.retryUntil.IsZero()
	if !retrying {
		app.log.Log("Starting double-click protection with %d ms delay", app.config.DelayMs)
	}
	app.hook.SetProtectedButtons(app.config.ProtectedButtons)
	app.hook.SetDragFix(app.config.DragFix, app.config.DragFixThreshold, app.config.PauseDuration)
	scrollDelay := 0
	if app.config.ScrollFix {
		scrollDelay = app.config.ScrollDelayMs
	}
	app.hook.SetScrollDelay(scrollDelay)
	err := app.hook.Start(time.Duration(app.config.DelayMs)*time.Millisecond, app.log.GetChannel())

	now := time.Now()
	switch {
	case err == nil:
		app.status, app.retryUntil = ipc.Active, time.Time{}
		app.saveProgress()
	case errors.Is(err, hooks.ErrPermission):
		app.status = ipc.Waiting
		if !retrying {
			help := permissionHelp
			if asked && passwordHelp != "" {
				help = passwordHelp
			}
			app.log.Log("⚠️ %s", help)
			app.retryUntil = now.Add(permissionPatience)
		} else if now.After(app.retryUntil) {
			app.log.Log("❌ Failed to start protection: %v", err)
			app.status, app.retryUntil = ipc.Failed, time.Time{}
		}
		app.retryAt = now.Add(permissionRetry)
		if asked || !app.requested {
			app.requested = true
			go requestPermission(asked)
		}
		if asked && passwordHelp != "" && !app.asking {
			app.asking = true
			go func() {
				err := askPermission()
				app.do(func() { app.permissionAnswered(err) })
			}()
		}
	default:
		app.log.Log("❌ Failed to start protection: %v", err)
		app.status, app.retryUntil = ipc.Failed, time.Time{}
	}
}

// permissionAnswered carries on after the system has asked for the password.
func (app *App) permissionAnswered(err error) {
	app.asking = false
	if err != nil {
		app.log.Log("❌ Permission was not set up: %v", err)
	}
	if app.status != ipc.Waiting && app.status != ipc.Failed { // stopped meanwhile
		return
	}
	if err != nil {
		app.status, app.retryUntil = ipc.Failed, time.Time{}
		return
	}
	now := time.Now()
	app.retryAt, app.retryUntil = now, now.Add(permissionSettles)
}

func (app *App) unprotect() {
	app.retryUntil = time.Time{}
	if app.status == ipc.Active {
		app.log.Log("Stopping double-click protection")
		if err := app.hook.Stop(); err != nil {
			app.log.Log("❌ %v", err)
		}
	}
	app.status = ipc.Stopped
	app.saveProgress()
}

func (app *App) toggleProtection() {
	if app.status == ipc.Active || !app.retryUntil.IsZero() {
		app.unprotect()
	} else {
		app.protect(true)
	}
}

func (app *App) blocked() int { return app.blockedBefore + app.hook.GetBlockedCount() }

func (app *App) setAutoStart(on bool) {
	if !on {
		if err := supervise.Disable(); err != nil {
			app.log.Log("❌ Failed to disable auto-start: %v", err)
		} else {
			app.log.Log("✅ Auto-start disabled")
		}
		app.autoStart = supervise.IsEnabled()
		return
	}
	if err := supervise.Enable(); err != nil {
		app.log.Log("❌ Failed to enable auto-start: %v", err)
		app.autoStart = supervise.IsEnabled()
		return
	}
	app.autoStart = true
	app.log.Log("✅ Auto-start enabled")
	if supervised {
		return
	}
	// The system only watches over a program it started itself, so hand over to one. It
	// waits for this one to end, and carries on from the saved progress.
	app.saveHandover()
	if err := supervise.LaunchSupervised(); err != nil {
		app.log.Log("⚠️ Automatic restart begins the next time you sign in: %v", err)
		app.saveProgress()
		return
	}
	app.hook.Stop()
	app.end(0)
}

// quit ends the program for good, until the user opens it or signs in again.
func (app *App) quit() {
	app.hook.Stop()
	if app.autoStart {
		supervise.Quitting()
	}
	forgetProgress()
	if app.window != nil {
		app.window.conn.Send(ipc.ToWindow{Event: ipc.Quit})
	}
	app.end(0)
}

func (app *App) end(code int) {
	select {
	case <-app.ending:
		return
	default:
	}
	app.exitCode = code
	close(app.ending)
	systray.Quit()
}

// watch checks that the program still works. If the hook hangs, the whole system's mouse
// waits for it, so the program is better off ending itself.
func (app *App) watch() {
	misses := 0
	for {
		select {
		case <-time.After(checkEvery):
		case <-app.ending:
			return
		}
		answer := make(chan bool, 1)
		go app.do(func() { answer <- app.hook.Alive(time.Second) })
		alive := false
		select {
		case alive = <-answer:
		case <-time.After(checkEvery):
		}
		if !alive {
			if misses++; misses == checkMisses {
				freeze()
			}
			continue
		}
		if misses > 0 {
			misses = 0
			// Windows may have dropped a hook that was too slow, without saying so
			app.do(func() {
				if app.status == ipc.Active {
					app.log.Log("⚠️ The mouse hook stopped answering for a moment and was renewed")
					app.blockedBefore = app.blocked()
					app.hook.Stop()
					app.hook.ResetBlockedCount()
					app.status = ipc.Stopped
					app.protect(false)
				}
			})
		}
		supervise.Heartbeat()
	}
}

// window is a connected window.
type window struct {
	conn *ipc.Conn
	pid  int
}

func (app *App) accept() {
	for {
		c, err := app.listener.Accept()
		if err != nil {
			return
		}
		go app.serve(ipc.NewConn(c))
	}
}

func (app *App) serve(conn *ipc.Conn) {
	defer conn.Close()
	var hello ipc.ToBackground
	if conn.Receive(&hello) != nil {
		return
	}
	if hello.Command == ipc.QuitApp { // an installer, whether or not a window is open
		app.do(app.quit)
		return
	}
	if hello.Command != ipc.Hello {
		return
	}
	w := &window{conn: conn, pid: hello.PID}
	refused := make(chan bool, 1)
	if !app.do(func() {
		refused <- app.window != nil
		if app.window != nil {
			app.showWindow()
			return
		}
		app.window = w
		app.sent, app.sentLog = ipc.State{}, 0
	}) {
		return
	}
	if <-refused {
		conn.Send(ipc.ToWindow{Event: ipc.AlreadyOpen})
		return
	}
	for {
		var m ipc.ToBackground
		if conn.Receive(&m) != nil {
			break
		}
		if !app.do(func() { app.handle(m) }) {
			return
		}
	}
	app.do(func() {
		if app.window == w {
			app.window = nil
		}
	})
}

func (app *App) handle(m ipc.ToBackground) {
	switch m.Command {
	case ipc.Start:
		if app.status != ipc.Active && !(app.status == ipc.Waiting && app.asking) {
			app.retryUntil = time.Time{}
			app.protect(true)
		}
	case ipc.Stop:
		app.unprotect()
	case ipc.SetConfig:
		if m.Config != nil {
			m.Config.Normalize()
			app.config = m.Config
			if err := app.config.Save(); err != nil {
				app.log.Log("❌ Could not save the settings: %v", err)
			}
		}
	case ipc.SetAutoStart:
		app.setAutoStart(m.On)
	case ipc.ClearLog:
		app.log.Clear()
	case ipc.QuitApp:
		app.quit()
	}
}

// updateWindow sends the state to the window if it has changed.
func (app *App) updateWindow() {
	if app.window == nil {
		return
	}
	state := ipc.State{
		Version:   version.Version,
		Status:    app.status,
		Supported: app.hook.IsSupported(),
		Blocked:   app.blocked(),
		Config:    *app.config,
		AutoStart: app.autoStart,
		Log:       app.sent.Log,
	}
	entries, logVersion, changed := app.log.Since(app.sentLog)
	if changed {
		state.Log = entries
	}
	s := app.sent
	if !changed && s.Version == state.Version && s.Status == state.Status && s.Blocked == state.Blocked &&
		s.AutoStart == state.AutoStart && sameConfig(s.Config, state.Config) {
		return
	}
	state.Buttons = hooks.GetMouseButtons()
	app.sent, app.sentLog = state, logVersion
	if app.window.conn.Send(ipc.ToWindow{State: &state}) != nil {
		app.window.conn.Close() // serve notices and forgets it
	}
}

func sameConfig(a, b config.Config) bool {
	buttons := slices.Equal(a.ProtectedButtons, b.ProtectedButtons)
	a.ProtectedButtons, b.ProtectedButtons = nil, nil
	return buttons && fmt.Sprint(a) == fmt.Sprint(b)
}

// showWindow brings the window to the front, or starts it.
func (app *App) showWindow() {
	if app.window != nil {
		allowForeground(app.window.pid)
		if app.window.conn.Send(ipc.ToWindow{Event: ipc.Show}) == nil {
			return
		}
	}
	if err := supervise.OpenWindow(); err != nil {
		app.log.Log("❌ Could not open the window: %v", err)
	}
}

func (app *App) setupTray() {
	systray.SetTemplateIcon(icon.Tray, icon.Tray) // the same as SetIcon, but for macOS
	// A left click opens the window, a right click opens the menu
	systray.SetOnTapped(func() { go app.do(app.showWindow) })

	show := systray.AddMenuItem("Show Click Guardian", "Open the window")
	app.toggle = systray.AddMenuItem("Start Protection", "Start or stop double-click protection")
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit Click Guardian", "Stop protection and quit")
	go func() {
		for {
			select {
			case <-show.ClickedCh:
				app.do(app.showWindow)
			case <-app.toggle.ClickedCh:
				app.do(app.toggleProtection)
			case <-quit.ClickedCh:
				app.do(app.quit)
			case <-app.ending:
				return
			}
		}
	}()
}

func (app *App) updateTray() {
	text, action := "Click Guardian - Inactive", "Start Protection"
	if app.status == ipc.Active {
		text, action = fmt.Sprintf("Click Guardian - Active\nBlocked clicks: %d", app.blocked()), "Stop Protection"
	}
	if text == app.trayText {
		return
	}
	app.trayText = text
	systray.SetTooltip(text)
	app.toggle.SetTitle(action)
}
