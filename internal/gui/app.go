package gui

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"fyne.io/systray"

	"click-guardian/internal/config"
	"click-guardian/internal/gui/components"
	"click-guardian/internal/gui/panels"
	"click-guardian/internal/gui/resources"
	"click-guardian/internal/gui/style"
	"click-guardian/internal/hooks"
	"click-guardian/internal/logger"
	"click-guardian/internal/version"
	"click-guardian/pkg/platform"
)

// refreshInterval is how often the window looks for new blocked clicks and log entries.
const refreshInterval = 150 * time.Millisecond

// Application represents the main GUI application
type Application struct {
	app    fyne.App
	window fyne.Window
	hook   hooks.MouseHook
	logger *logger.Logger
	config *config.Config

	isRunning atomic.Bool
	isHidden  atomic.Bool

	// UI components, only used on the UI thread
	ring         *components.StatusRing
	counter      *components.Counter
	statusText   *canvas.Text
	toggleButton *components.ActionButton
	delaySlider  *widget.Slider
	activity     *components.ActivityList
	pages        *components.Pages
	panelOpen    bool
	logVersion   uint64
	shownBlocked int
	titleStyled  bool
	minimized    bool

	// System tray
	trayRestore *systray.MenuItem
	trayToggle  atomic.Pointer[systray.MenuItem] // nil until the tray is ready
	trayQuit    *systray.MenuItem

	// Cleanup control
	shutdownChan chan struct{}
	shutdownOnce sync.Once

	// Store checkbox states to avoid UI thread issues during shutdown
	minimizeToTrayEnabled bool
}

// NewApplication creates a new GUI application
func NewApplication() *Application {
	app.SetMetadata(fyne.AppMetadata{
		ID:      "io.github.ahs12.click-guardian",
		Name:    "Click Guardian",
		Version: version.Version,
		// All window work already goes through fyne.Do, so Fyne can skip its thread checks
		Migrations: map[string]bool{"fyneDo": true},
	})
	a := app.New()
	a.SetIcon(resources.GetAppIcon()) // Use our modern shield icon
	a.Settings().SetTheme(style.Theme{})

	cfg := config.LoadConfig() // Load saved config instead of default

	// Set window title with version
	windowTitle := fmt.Sprintf("Click Guardian v%s", version.GetVersionString())
	w := a.NewWindow(windowTitle)

	return &Application{
		app:                   a,
		window:                w,
		hook:                  hooks.NewMouseHook(),
		logger:                logger.NewLogger(cfg.MaxLogLines),
		config:                cfg,
		shutdownChan:          make(chan struct{}),
		minimizeToTrayEnabled: cfg.MinimizeToTray, // Use saved preference
	}
}

// Run starts the application
func (app *Application) Run() {
	app.setupUI()
	app.setupSystemTray()
	app.logger.Start()

	// Initialize log
	app.logger.Log("Click Guardian application started")
	if !app.hook.IsSupported() {
		app.logger.Log("❌ Mouse hooking not supported on this platform")
	} else {
		app.logger.Log("Choose a delay and click 'Start Protection' to begin")
	}
	app.logger.Log("✅ Settings loaded: %dms delay, minimize to tray: %v", app.config.DelayMs, app.config.MinimizeToTray)

	// Keep the counter, log and tray tooltip up to date
	go app.refreshLoop()

	// Set window close behavior based on stored state (avoid UI thread issues)
	app.window.SetCloseIntercept(app.handleWindowClose)

	app.window.ShowAndRun()

	// Cleanup when application finally quits
	app.cleanup()
}

// RunMinimized starts the application minimized to system tray
func (app *Application) RunMinimized() {
	app.setupUI()
	app.setupSystemTray()
	app.logger.Start()

	// Initialize log
	app.logger.Log("Click Guardian application started (minimized)")
	if !app.hook.IsSupported() {
		app.logger.Log("❌ Mouse hooking not supported on this platform")
	} else {
		app.logger.Log("Application started minimized to system tray")

		// Auto-start protection when launched minimized (from Windows startup)
		go func() {
			// Small delay to ensure everything is initialized
			time.Sleep(1 * time.Second)
			app.startProtection()
			app.logger.Log("🚀 Protection auto-started on Windows startup")
		}()
	}
	app.logger.Log("✅ Settings loaded: %dms delay, minimize to tray: %v", app.config.DelayMs, app.config.MinimizeToTray)

	// Keep the counter, log and tray tooltip up to date
	go app.refreshLoop()

	// Set window close behavior based on stored state (avoid UI thread issues)
	app.window.SetCloseIntercept(app.handleWindowClose)

	// Start minimized to tray
	app.isHidden.Store(true)
	app.syncRing()

	// Show window briefly then hide it (required for Fyne to initialize properly)
	app.window.Resize(app.windowSize())
	app.window.SetFixedSize(true)
	app.window.CenterOnScreen()

	// Use a goroutine to hide the window after showing
	go func() {
		fyne.Do(func() {
			app.window.Show()
		})
		// Small delay to ensure window is properly initialized
		time.Sleep(100 * time.Millisecond)
		fyne.Do(func() {
			app.window.Hide()
		})
	}()

	// Run the application
	app.window.ShowAndRun()

	// Cleanup when application finally quits
	app.cleanup()
}

// RunWithAutoProtect starts the application and automatically enables protection
func (app *Application) RunWithAutoProtect() {
	app.setupUI()
	app.setupSystemTray()
	app.logger.Start()

	// Initialize log
	app.logger.Log("Click Guardian application started with auto-protect")
	if !app.hook.IsSupported() {
		app.logger.Log("❌ Mouse hooking not supported on this platform")
	} else {
		// Auto-start protection
		go func() {
			// Small delay to ensure everything is initialized
			time.Sleep(1 * time.Second)
			app.startProtection()
			app.logger.Log("🚀 Protection auto-started")
		}()
	}
	app.logger.Log("✅ Settings loaded: %dms delay, minimize to tray: %v", app.config.DelayMs, app.config.MinimizeToTray)

	// Keep the counter, log and tray tooltip up to date
	go app.refreshLoop()

	// Set window close behavior based on stored state (avoid UI thread issues)
	app.window.SetCloseIntercept(app.handleWindowClose)

	app.window.ShowAndRun()

	// Cleanup when application finally quits
	app.cleanup()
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
	app.ring.OnTextAlpha = func(a float32) {
		caption.Color = style.WithAlpha(style.Text, uint8(255*a))
		app.statusText.Color = style.WithAlpha(style.Text, uint8(0xd0*a))
		caption.Refresh()
		app.statusText.Refresh()
		app.counter.SetAlpha(a)
	}
	status := container.NewStack(app.ring, container.NewCenter(
		container.New(layout.NewCustomPaddedVBoxLayout(0), caption, app.counter, app.statusText)))

	app.toggleButton = components.NewActionButton("Start Protection", style.Green, app.toggleProtection)

	// Delay
	slider, delayRow := components.NewValueSlider("Delay", 5, 500, 5, float64(app.config.DelayMs),
		func(v float64) string { return fmt.Sprintf("%.0f ms", v) },
		func(v float64) {
			app.config.DelayMs = int(v)
			app.config.Save()
		})
	app.delaySlider = slider
	delayCard := components.NewCard(delayRow)

	// Activity log
	app.activity = components.NewActivityList()
	clearButton := widget.NewButton("Clear", app.logger.Clear)
	clearButton.Importance = widget.LowImportance
	logHeader := container.NewHBox(
		container.NewCenter(components.NewHeading("Activity Log")), layout.NewSpacer(), clearButton)
	logCard := components.NewCard(container.NewBorder(logHeader, nil, nil, nil, app.activity.Object))

	// About and Settings sit in the empty corner beside the circle
	corner := container.NewBorder(container.New(layout.NewCustomPaddedHBoxLayout(2),
		layout.NewSpacer(),
		components.NewIconButton(components.GlyphInfo, "About", func() { app.pages.Open("About", panels.About()) }),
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

	app.app.Lifecycle().SetOnStarted(func() { app.titleStyled = styleTitleBar(app.window) })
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

// showSettings slides in the settings page.
func (app *Application) showSettings() {
	app.pages.Open("Settings", panels.Settings(app.config, platform.IsAutoStartEnabled(), app.isRunning.Load(), panels.SettingsCallbacks{
		OnMinimizeToTrayChanged: func(val bool) {
			app.minimizeToTrayEnabled = val
			app.config.MinimizeToTray = val
			app.config.Save()
		},
		OnAutoStartChanged: app.onAutoStartChanged,
		OnProtectedButtonsChanged: func(buttons []string) {
			app.config.ProtectedButtons = buttons
			app.config.Save()
			app.logger.Log("✅ Mouse button protection updated: %v", buttons)
		},
		OnDragFixChanged: func(val bool) {
			app.config.DragFix = val
			app.config.Save()
			app.logger.Log("Settings updated: Drag Fix = %v", val)
			app.applyDragFix()
		},
		OnDragFixThresholdChanged: func(val int) {
			app.config.DragFixThreshold = val
			app.config.Save()
			app.applyDragFix()
		},
		OnPauseDurationChanged: func(val int) {
			app.config.PauseDuration = val
			app.config.Save()
			app.applyDragFix()
		},
	}))
}

// applyDragFix passes the drag fix settings to the hook if it is active.
func (app *Application) applyDragFix() {
	if !app.isRunning.Load() {
		return
	}
	if wh, ok := app.hook.(*hooks.WindowsHook); ok {
		wh.SetDragFix(app.config.DragFix, app.config.DragFixThreshold, app.config.PauseDuration)
	}
}

// syncRing lets the ring animate only while it can be seen.
func (app *Application) syncRing() {
	app.ring.SetVisible(!app.isHidden.Load() && !app.minimized && !app.panelOpen)
}

// toggleProtection handles both start and stop protection
func (app *Application) toggleProtection() {
	if app.isRunning.Load() {
		app.stopProtection()
	} else {
		app.startProtection()
	}
}

func (app *Application) startProtection() {
	if !app.hook.IsSupported() {
		app.logger.Log("❌ Mouse hooking not supported on this platform")
		return
	}
	if !app.isRunning.CompareAndSwap(false, true) {
		return
	}

	delayMs := app.config.DelayMs
	app.showState(components.RingActive)
	app.logger.Log("Starting double-click protection with %d ms delay", delayMs)

	// Set protected buttons and drag fix settings before starting the hook
	if wh, ok := app.hook.(*hooks.WindowsHook); ok {
		wh.SetProtectedButtons(app.config.ProtectedButtons)
		wh.SetDragFix(app.config.DragFix, app.config.DragFixThreshold, app.config.PauseDuration)
	}

	err := app.hook.Start(time.Duration(delayMs)*time.Millisecond, app.logger.GetChannel())
	if err != nil {
		app.logger.Log("❌ Failed to start protection: %v", err)
		app.isRunning.Store(false)
		app.showState(components.RingFailed)
	}
	app.updateTray()
}

func (app *Application) stopProtection() {
	if !app.isRunning.CompareAndSwap(true, false) {
		return
	}

	app.logger.Log("Stopping double-click protection")
	app.hook.Stop()
	app.showState(components.RingStopped)
	app.updateTray()
}

// showState updates everything in the window that depends on the protection state.
func (app *Application) showState(state components.RingState) {
	fyne.Do(func() {
		// Started or stopped from the tray: Settings shows what can be changed in the old state
		app.pages.Close()
		app.ring.SetState(state)
		if state == components.RingActive {
			app.statusText.Text = "Active"
			app.toggleButton.Set("Stop Protection", style.Raised)
			// The delay can't change while protection is active
			app.delaySlider.Disable()
		} else {
			app.statusText.Text = "Stopped"
			if state == components.RingFailed {
				app.statusText.Text = "Failed to start"
			}
			app.toggleButton.Set("Start Protection", style.Green)
			app.delaySlider.Enable()
		}
		app.statusText.Refresh()
	})
}

func (app *Application) cleanup() {
	app.shutdownOnce.Do(func() {
		fmt.Println("Cleanup called from main thread")
		// This is now mainly for the normal app termination path
		// The quitApplication function handles immediate shutdown
	})
}

// setupSystemTray initializes the system tray
func (app *Application) setupSystemTray() {
	go func() {
		systray.Run(app.onTrayReady, app.onTrayExit)
	}()
}

// onTrayReady is called when the system tray is ready
func (app *Application) onTrayReady() {
	// Set the system tray icon
	systray.SetIcon(resources.GetTrayIcon().Content())
	systray.SetTitle("Click Guardian")

	// A left click opens the window, a right click opens the menu
	systray.SetOnTapped(app.showFromTray)

	app.trayRestore = systray.AddMenuItem("Show Click Guardian", "Restore the application window")
	app.trayToggle.Store(systray.AddMenuItem("Start Protection", "Start or stop double-click protection"))
	systray.AddSeparator()
	app.trayQuit = systray.AddMenuItem("Quit Application", "Completely quit the application")

	// Set the initial tooltip and menu text
	app.updateTray()

	// Handle tray menu clicks
	go func() {
		defer func() {
			// Cleanup when this goroutine exits
			if r := recover(); r != nil {
				fmt.Printf("Tray menu handler recovered from panic: %v\n", r)
			}
		}()

		for {
			select {
			case <-app.trayRestore.ClickedCh:
				func() {
					defer func() {
						if r := recover(); r != nil {
							fmt.Printf("Recovery during show from tray: %v\n", r)
						}
					}()
					app.showFromTray()
				}()
			case <-app.trayToggle.Load().ClickedCh:
				fyne.Do(app.toggleProtection) // the same as pressing the button in the window
			case <-app.trayQuit.ClickedCh:
				func() {
					defer func() {
						if r := recover(); r != nil {
							fmt.Printf("Recovery during quit from tray: %v\n", r)
						}
					}()
					app.quitApplication()
				}()
				return
			case <-app.shutdownChan:
				// Graceful shutdown
				return
			}
		}
	}()
}

// onTrayExit is called when the system tray exits
func (app *Application) onTrayExit() {
	// Ensure cleanup is called when tray exits
	app.cleanup()
}

// minimizeToTray hides the window and shows a notification
func (app *Application) minimizeToTray() {
	app.isHidden.Store(true)
	fyne.Do(func() {
		app.syncRing()
		app.window.Hide()
	})
	// Don't log during potential shutdown to avoid deadlocks
	if app.logger != nil {
		func() {
			defer func() {
				if r := recover(); r != nil {
					// Ignore logger errors during shutdown
				}
			}()
			app.logger.Log("Application minimized to system tray")
		}()
	}
}

// showFromTray shows the window from the system tray
func (app *Application) showFromTray() {
	wasHidden := app.isHidden.Swap(false)
	fyne.Do(func() {
		app.window.Show()
		restore(app.window)
		app.window.RequestFocus() // it may be open behind other windows
		app.syncRing()
	})
	if !wasHidden {
		return
	}
	// Don't log during potential shutdown to avoid deadlocks
	if app.logger != nil {
		func() {
			defer func() {
				if r := recover(); r != nil {
					// Ignore logger errors during shutdown
				}
			}()
			app.logger.Log("Application restored from system tray")
		}()
	}
}

// quitApplication properly closes the application
func (app *Application) quitApplication() {
	fmt.Println("User requested application quit")

	// Stop everything immediately and directly
	if app.isRunning.CompareAndSwap(true, false) {
		fmt.Println("Stopping mouse hook protection...")
		app.hook.Stop()
	}

	// Signal all goroutines to stop
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("Recovery during shutdown signal: %v\n", r)
			}
		}()
		close(app.shutdownChan)
	}()

	// Stop logger
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("Recovery during logger stop: %v\n", r)
			}
		}()
		app.logger.Stop()
	}()

	// Quit system tray
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("Recovery during systray quit: %v\n", r)
			}
		}()
		systray.Quit()
	}()

	fmt.Println("Cleanup completed, quitting app...")

	// Quit the Fyne app directly on the main thread
	fyne.Do(func() {
		app.app.Quit()
	})
}

// handleWindowClose handles the window close event safely
func (app *Application) handleWindowClose() {
	if app.minimizeToTrayEnabled {
		app.minimizeToTray()
	} else {
		app.quitApplication()
	}
}

// refreshLoop brings new blocked clicks and log entries to the window and tray.
func (app *Application) refreshLoop() {
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()

	lastBlocked := app.hook.GetBlockedCount()
	for {
		select {
		case <-ticker.C:
			count := app.hook.GetBlockedCount()
			if count != lastBlocked {
				lastBlocked = count
				app.updateTray()
			}
			if !app.isHidden.Load() {
				fyne.Do(func() { app.refreshWindow(count) })
			}
		case <-app.shutdownChan:
			// Graceful shutdown
			return
		}
	}
}

// refreshWindow shows the count and any new log entries. It draws nothing if both are unchanged.
func (app *Application) refreshWindow(count int) {
	if !app.titleStyled { // the native window exists only once it has been shown
		app.titleStyled = styleTitleBar(app.window)
	}
	if m := isMinimized(app.window); m != app.minimized {
		app.minimized = m
		app.syncRing()
	}
	if app.minimized {
		return // caught up once the window is back
	}
	if count != app.shownBlocked {
		if count > app.shownBlocked {
			app.ring.Ripple()
		}
		app.shownBlocked = count
		app.counter.SetValue(count)
	}
	if entries, version, changed := app.logger.Since(app.logVersion); changed {
		app.logVersion = version
		app.activity.Show(entries)
	}
}

// updateTray updates the tray tooltip and menu with the current status and blocked count
func (app *Application) updateTray() {
	// Ensure this runs on the main thread
	fyne.Do(func() {
		tooltip, action := "Click Guardian - Inactive", "Start Protection"
		if app.isRunning.Load() {
			tooltip = fmt.Sprintf("Click Guardian - Active\nBlocked clicks: %d", app.hook.GetBlockedCount())
			action = "Stop Protection"
		}
		if item := app.trayToggle.Load(); item != nil {
			systray.SetTooltip(tooltip)
			item.SetTitle(action)
		}
	})
}

// onAutoStartChanged handles the auto-start checkbox state change
func (app *Application) onAutoStartChanged(checked bool) {
	if checked {
		err := platform.EnableAutoStart()
		if err != nil {
			app.logger.Log("❌ Failed to enable auto-start: %v", err)
		} else {
			app.logger.Log("✅ Auto-start with Windows enabled")
		}
	} else {
		err := platform.DisableAutoStart()
		if err != nil {
			app.logger.Log("❌ Failed to disable auto-start: %v", err)
		} else {
			app.logger.Log("✅ Auto-start with Windows disabled")
		}
	}
}
