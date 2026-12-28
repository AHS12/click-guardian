// Package panels builds the pages that slide in over the main window.
package panels

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"click-guardian/internal/config"
	"click-guardian/internal/gui/components"
	"click-guardian/internal/hooks"
)

// SettingsCallbacks are told about each change as it is made.
type SettingsCallbacks struct {
	OnMinimizeToTrayChanged   func(bool)
	OnAutoStartChanged        func(bool)
	OnProtectedButtonsChanged func([]string)
	OnDragFixChanged          func(bool)
	OnDragFixThresholdChanged func(int)
	OnPauseDurationChanged    func(int)
}

// Settings builds the settings page. The hook reads its settings when protection starts,
// so those are locked while it is active.
func Settings(cfg *config.Config, autoStart, active bool, cb SettingsCallbacks) fyne.CanvasObject {
	general := container.NewVBox(
		components.NewHeading("General"),
		components.NewToggle("Minimize to tray when closing", cfg.MinimizeToTray, cb.OnMinimizeToTrayChanged),
		components.NewToggle("Start with Windows", autoStart, cb.OnAutoStartChanged),
	)
	page := container.NewVBox(components.NewCard(general))
	if active {
		page.Add(container.New(layout.NewCustomPaddedLayout(6, 2, 14, 14),
			components.NewNote("Stop protection to change the settings below.")))
	}
	page.Add(components.NewCard(protectedButtons(cfg, active, cb.OnProtectedButtonsChanged)))
	page.Add(components.NewCard(dragFix(cfg, active, cb)))
	return page
}

func protectedButtons(cfg *config.Config, locked bool, changed func([]string)) fyne.CanvasObject {
	protected := map[string]bool{}
	for _, id := range cfg.ProtectedButtons {
		protected[id] = true
	}

	available := hooks.GetMouseButtons()
	toggles := make([]*components.Toggle, len(available))
	save := func(bool) {
		var selected []string
		for i, t := range toggles {
			if t.On {
				selected = append(selected, available[i].ID)
			}
		}
		if len(selected) == 0 { // at least one button stays protected
			for i := range available {
				if available[i].ID == "left" {
					toggles[i].SetOn(true) // comes back here with left selected
					return
				}
			}
		}
		changed(selected)
	}

	box := container.NewVBox(components.NewHeading("Protected buttons"))
	for i, b := range available {
		toggles[i] = components.NewToggle(b.Name, protected[b.ID], save)
		if locked {
			toggles[i].Disable()
		}
		box.Add(toggles[i])
	}
	return box
}

func dragFix(cfg *config.Config, locked bool, cb SettingsCallbacks) fyne.CanvasObject {
	threshold, thresholdRow := components.NewValueSlider("Drag fix threshold", 5, 100, 5, float64(cfg.DragFixThreshold),
		func(v float64) string { return fmt.Sprintf("%.0f ms", v) },
		func(v float64) { cb.OnDragFixThresholdChanged(int(v)) })
	pause, pauseRow := components.NewValueSlider("High privilege pause", 1, 5, 1, float64(cfg.PauseDuration),
		func(v float64) string { return fmt.Sprintf("%.0f s", v) },
		func(v float64) { cb.OnPauseDurationChanged(int(v)) })

	enable := func(on bool) {
		for _, s := range []*widget.Slider{threshold, pause} {
			if on {
				s.Enable()
			} else {
				s.Disable()
			}
		}
	}
	enable(cfg.DragFix && !locked)

	toggle := components.NewToggle("Enable drag fix", cfg.DragFix, func(on bool) {
		enable(on)
		cb.OnDragFixChanged(on)
	})
	if locked {
		toggle.Disable()
	}

	return container.NewVBox(
		components.NewHeading("Drag fix (experimental)"),
		toggle,
		components.NewNote("Ignores brief release signals during a drag, so items aren't dropped by accident."),
		thresholdRow,
		pauseRow,
		components.NewNote("Protection pauses for this long when you use an app running as administrator, to prevent stuck drags."),
	)
}
