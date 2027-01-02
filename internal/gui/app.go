// Package gui is the window. It shows what the background program tells it and sends back
// what the user does; closing it ends this program, and with it the memory it used.
package gui

import (
	"errors"
	"fmt"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"click-guardian/internal/config"
	"click-guardian/internal/gui/components"
	"click-guardian/internal/gui/panels"
	"click-guardian/internal/gui/resources"
	"click-guardian/internal/gui/smooth"
	"click-guardian/internal/gui/style"
	"click-guardian/internal/ipc"
	"click-guardian/internal/logger"
	"click-guardian/internal/update"
	"click-guardian/internal/version"
)

const (
	windowCheck = 150 * time.Millisecond // how often to look whether the window is minimized

	// A short break in the connection isn't worth showing: the background program is
	// back within a second when it hands over to a new one.
	lostAfter = 1500 * time.Millisecond
)

// Application is the window. Its fields are only used on the UI thread.
type Application struct {
	app    fyne.App
	window fyne.Window
	link   *Link
	state  ipc.State
	config config.Config // as changed here, which is the only place it changes

	ring          *components.StatusRing
	counter       *components.Counter
	statusText    *canvas.Text
	toggleButton  *components.ActionButton
	pacer         *smooth.Pacer
	delaySlider   *widget.Slider
	activity      *components.ActivityList
	pages         *components.Pages
	panelOpen     bool
	about         *components.Panel // nil until it is opened
	settings      *components.Panel // the same
	settingsShows settingsState
	shownBlocked  int
	shownLog      []logger.Entry
	titleStyled   bool
	minimized     bool
	lost          bool // no connection for a while
	started       bool // the window is on screen

	// How the window was opened after an update, for before Run
	Updated      bool // the updater waits to hear whether this version works
	UpdateFailed bool // this version was put back
	Protect      bool // protection was asked for
}

// NewApplication creates the window for a connected link.
func NewApplication(link *Link, state ipc.State) *Application {
	app.SetMetadata(fyne.AppMetadata{
		ID:      "io.github.ahs12.click-guardian",
		Name:    "Click Guardian",
		Version: version.Version,
		// All window work already goes through fyne.Do, so Fyne can skip its thread checks
		Migrations: map[string]bool{"fyneDo": true},
	})
	a := app.New()
	a.SetIcon(resources.GetAppIcon())
	a.Settings().SetTheme(style.Theme{})
	return &Application{
		app:    a,
		window: a.NewWindow(fmt.Sprintf("Click Guardian v%s", version.GetVersionString())),
		link:   link,
		state:  state,
		config: state.Config,
	}
}

// Run shows the window until it is closed.
func (app *Application) Run() {
	app.setupUI()

	// Open in the current state, without playing the change to it
	app.ring.SetVisible(false)
	app.showStatus()
	app.syncRing()
	app.show(app.state)

	go app.receive()
	if !app.Updated { // the updater still needs its files
		go update.Clean()
	}
	go func() {
		for range time.Tick(windowCheck) {
			fyne.Do(app.checkWindow)
		}
	}()
	app.window.ShowAndRun()
	app.link.Close()
}

// receive brings the background program's messages to the window.
func (app *Application) receive() {
	for m := range app.link.Messages {
		fyne.Do(func() {
			switch {
			case m.Event == ipc.Show:
				app.window.Show()
				restore(app.window)
				app.window.RequestFocus() // it may be open behind other windows
			case m.Event == ipc.Quit:
				app.quit()
			case m.State != nil:
				app.show(*m.State)
			default:
				app.lost = true
				app.showStatus()
			}
		})
	}
}

// show brings the window up to date with a new state.
func (app *Application) show(state ipc.State) {
	changed := state.Status != app.state.Status || app.lost
	app.state, app.lost = state, false
	if changed {
		app.showStatus()
	}
	app.refreshWindow()
	app.afterUpdate()
}

// afterUpdate reports to the updater how this version does, or shows that the update failed,
// once it is clear whether protection is back. Waiting for permission is fine: the old
// version would have to wait for it as well.
func (app *Application) afterUpdate() {
	if !app.started || app.Protect && app.state.Status == ipc.Stopped {
		return
	}
	if app.Updated {
		app.Updated = false
		var err error
		if app.state.Status == ipc.Failed {
			err = errors.New("protection did not start")
		}
		update.Confirm(err)
	}
	if app.UpdateFailed {
		app.showAbout()
		app.UpdateFailed = false
	}
}

func (app *Application) setupUI() {
	// Status circle with the counter inside
	app.ring = components.NewStatusRing()
	app.counter = components.NewCounter()
	caption := canvas.NewText("Blocked Double Clicks", style.Text)
	caption.TextSize = 13
	caption.Alignment = fyne.TextAlignCenter
	app.statusText = canvas.NewText("Stopped", style.WithAlpha(style.Text, 0xd0))
	app.statusText.TextSize = 13
	app.statusText.Alignment = fyne.TextAlignCenter
	shown := float32(1)
	app.ring.OnTextAlpha = func(a float32) {
		if a = style.Shade(a); a == shown {
			return
		}
		shown = a
		caption.Color = style.WithAlpha(style.Text, uint8(255*a))
		app.statusText.Color = style.WithAlpha(style.Text, uint8(0xd0*a))
		caption.Refresh()
		app.statusText.Refresh()
		app.counter.SetAlpha(a)
	}
	status := container.NewStack(app.ring, container.NewCenter(
		container.New(layout.NewCustomPaddedVBoxLayout(0), caption, app.counter, app.statusText)))

	app.toggleButton = components.NewActionButton(components.IconStart, "Start Protection", style.Green, app.toggleProtection)

	// Delay
	slider, delayRow := components.NewValueSlider("Delay", 5, 500, 5, float64(app.config.DelayMs),
		func(v float64) string { return fmt.Sprintf("%.0f ms", v) },
		func(v float64) {
			app.config.DelayMs = int(v)
			app.saveConfig()
		})
	app.delaySlider = slider
	delayCard := components.NewCard(delayRow)

	// Activity log
	app.activity = components.NewActivityList()
	clearButton := widget.NewButton("Clear", func() { app.link.Send(ipc.ToBackground{Command: ipc.ClearLog}) })
	clearButton.Importance = widget.LowImportance
	logHeader := container.NewHBox(
		container.NewCenter(components.NewHeading("Activity Log")), layout.NewSpacer(), clearButton)
	logCard := components.NewCard(container.NewBorder(logHeader, nil, nil, nil, app.activity.Object))

	// About and Settings sit in the empty corner beside the circle
	corner := container.NewBorder(container.New(layout.NewCustomPaddedHBoxLayout(2),
		layout.NewSpacer(),
		components.NewIconButton(components.GlyphInfo, "About", app.showAbout),
		components.NewIconButton(components.GlyphSettings, "Settings", app.showSettings),
	), nil, nil, nil)

	top := container.New(layout.NewCustomPaddedVBoxLayout(8),
		container.NewStack(container.NewCenter(status), corner),
		container.NewCenter(app.toggleButton),
		container.New(layout.NewCustomPaddedLayout(8, 4, 0, 0), delayCard),
	)
	main := container.New(layout.NewCustomPaddedLayout(4, 12, 12, 12),
		container.NewBorder(top, nil, nil, nil, logCard))

	app.pages = components.NewPages(main)
	app.pages.OnChanged = func(open bool) {
		app.panelOpen = open
		app.syncRing()
	}

	app.app.Lifecycle().SetOnStarted(func() {
		app.titleStyled = styleTitleBar(app.window)
		app.pacer = smooth.Start(app.window)
		style.OnAnimate = app.pacer.For
		app.started = true
		app.afterUpdate()
	})
	app.window.SetCloseIntercept(app.handleWindowClose)
	app.window.SetPadded(false)
	app.window.SetContent(app.pages.Object)
	app.window.Canvas().SetOnTypedKey(func(e *fyne.KeyEvent) {
		if e.Name == fyne.KeyEscape {
			app.pages.Close()
		}
	})
	app.window.Resize(app.windowSize())
	app.window.SetFixedSize(true) // Disable resizing and maximize button
	app.window.CenterOnScreen()
}

// windowSize is the configured size, but never too small for the content.
func (app *Application) windowSize() fyne.Size {
	return fyne.NewSize(float32(app.config.WindowWidth), float32(app.config.WindowHeight)).Max(fyne.NewSize(380, 680))
}

// showAbout slides in the about page.
func (app *Application) showAbout() {
	if app.about == nil {
		app.about = app.pages.NewPanel("About", panels.About(panels.AboutCallbacks{
			Protecting: func() bool { return app.state.Status == ipc.Active || app.state.Status == ipc.Waiting },
			Quit:       app.quit,
			Failed:     app.UpdateFailed,
		}))
	}
	app.pages.Open(app.about)
}

// settingsState is what the settings page shows that can change without it.
type settingsState struct{ active, autoStart bool }

// showSettings slides in the settings page.
func (app *Application) showSettings() {
	shows := settingsState{app.state.Status == ipc.Active, app.state.AutoStart}
	if app.settings == nil || app.settingsShows != shows {
		app.settings, app.settingsShows = app.newSettings(), shows
	}
	app.pages.Open(app.settings)
}

func (app *Application) newSettings() *components.Panel {
	return app.pages.NewPanel("Settings", panels.Settings(&app.config, app.state.Buttons, app.state.AutoStart, app.state.Status == ipc.Active, panels.SettingsCallbacks{
		OnMinimizeToTrayChanged: func(val bool) {
			app.config.MinimizeToTray = val
			app.saveConfig()
		},
		OnAutoStartChanged: func(val bool) {
			app.link.Send(ipc.ToBackground{Command: ipc.SetAutoStart, On: val})
			app.settings = nil // it may not work out, so show what it really is next time
		},
		OnProtectedButtonsChanged: func(buttons []string) {
			app.config.ProtectedButtons = buttons
			app.saveConfig()
		},
		OnDragFixChanged: func(val bool) {
			app.config.DragFix = val
			app.saveConfig()
		},
		OnDragFixThresholdChanged: func(val int) {
			app.config.DragFixThreshold = val
			app.saveConfig()
		},
		OnPauseDurationChanged: func(val int) {
			app.config.PauseDuration = val
			app.saveConfig()
		},
		OnScrollFixChanged: func(val bool) {
			app.config.ScrollFix = val
			app.saveConfig()
		},
		OnScrollDelayChanged: func(val int) {
			app.config.ScrollDelayMs = val
			app.saveConfig()
		},
	}))
}

func (app *Application) saveConfig() {
	c := app.config
	app.link.Send(ipc.ToBackground{Command: ipc.SetConfig, Config: &c})
}

// syncRing lets the ring animate only while it can be seen.
func (app *Application) syncRing() {
	app.ring.SetVisible(!app.minimized && !app.panelOpen)
}

func (app *Application) toggleProtection() {
	command := ipc.Start
	if app.state.Status == ipc.Active {
		command = ipc.Stop
	}
	app.link.Send(ipc.ToBackground{Command: command})
}

// showStatus updates everything in the window that depends on the protection state.
func (app *Application) showStatus() {
	// Started or stopped from the tray: Settings shows what can be changed in the old state
	app.pages.Close()
	ring, text := components.RingStopped, "Stopped"
	switch {
	case app.lost:
		text = "Restarting..."
	case app.state.Status == ipc.Active:
		ring, text = components.RingActive, "Active"
	case app.state.Status == ipc.Waiting:
		text = "Needs permission"
	case app.state.Status == ipc.Failed:
		ring, text = components.RingFailed, "Failed to start"
	}
	app.ring.SetState(ring)
	app.statusText.Text = text
	app.statusText.Refresh()
	if ring == components.RingActive {
		app.toggleButton.Set(components.IconStop, "Stop Protection", style.Raised)
		app.delaySlider.Disable() // it can't change while protection is active
	} else {
		app.toggleButton.Set(components.IconStart, "Start Protection", style.Green)
		app.delaySlider.Enable()
	}
}

// handleWindowClose ends this program. The background program stays, or quits as well
// if the user has chosen that.
func (app *Application) handleWindowClose() {
	if !app.config.MinimizeToTray {
		app.link.Send(ipc.ToBackground{Command: ipc.QuitApp})
	}
	app.quit()
}

// quit ends the program at once. Fyne's own way out can wait forever for an event it has
// lost, and there is nothing to save here: the background program has the settings.
func (app *Application) quit() {
	if app.Updated && app.started { // closed before protection was on, which is no reason to go back
		update.Confirm(nil)
	}
	app.link.Close()
	os.Exit(0)
}

func (app *Application) checkWindow() {
	if app.pacer != nil {
		app.pacer.SetActive(pointerOver(app.window)) // for scrolling and dragging
	}
	if !app.titleStyled { // the native window exists only once it has been shown
		app.titleStyled = styleTitleBar(app.window)
	}
	if m := isMinimized(app.window); m != app.minimized {
		app.minimized = m
		app.syncRing()
		app.refreshWindow()
	}
}

// refreshWindow shows the count and any new log entries. It draws nothing if both are
// unchanged, or while the window is minimized.
func (app *Application) refreshWindow() {
	if app.minimized {
		return // caught up once the window is back
	}
	if count := app.state.Blocked; count != app.shownBlocked {
		if count > app.shownBlocked {
			app.ring.Ripple()
		}
		app.shownBlocked = count
		app.counter.SetValue(count)
	}
	if log := app.state.Log; !sameLog(log, app.shownLog) {
		app.shownLog = log
		app.activity.Show(log)
	}
}

// sameLog compares by the ends: entries are only added, dropped from the front or cleared.
func sameLog(a, b []logger.Entry) bool {
	return len(a) == len(b) && (len(a) == 0 || a[0].ID == b[0].ID && a[len(a)-1].ID == b[len(b)-1].ID && a[0].Time.Equal(b[0].Time))
}
