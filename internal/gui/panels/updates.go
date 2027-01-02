package panels

import (
	"errors"
	"fmt"
	"net/url"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"click-guardian/internal/gui/components"
	"click-guardian/internal/gui/style"
	"click-guardian/internal/update"
	"click-guardian/internal/version"
)

// updates is the button that looks for a new version, and the line that says what it found.
type updates struct {
	cb      AboutCallbacks
	button  *components.ActionButton
	text    *canvas.Text
	release *update.Release
	busy    bool
}

func newUpdates(cb AboutCallbacks) fyne.CanvasObject {
	u := &updates{cb: cb, text: canvas.NewText("", style.Muted)}
	u.text.TextSize = 13
	u.text.Alignment = fyne.TextAlignCenter
	u.button = components.NewActionButton(components.IconUpdate, "Check for Updates", style.Raised, u.tapped)
	if cb.Failed {
		u.failed()
	}
	return container.New(layout.NewCustomPaddedVBoxLayout(6), container.NewCenter(u.button), u.text)
}

func (u *updates) say(format string, args ...any) {
	u.text.Text = fmt.Sprintf(format, args...)
	u.text.Refresh()
}

func (u *updates) tapped() {
	switch {
	case u.busy:
	case u.release == nil:
		u.busy = true
		u.say("Checking...")
		go func() {
			r, err := update.Check(version.Version)
			fyne.Do(func() { u.checked(r, err) })
		}()
	case u.release.Self:
		u.busy = true
		u.say("Downloading...")
		go u.install(u.release)
	default:
		if page, err := url.Parse(downloadPage()); err == nil {
			fyne.CurrentApp().OpenURL(page)
		}
	}
}

func (u *updates) checked(r *update.Release, err error) {
	u.busy = false
	switch {
	case err != nil:
		u.say("Could not check. Try again later.")
	case r == nil:
		u.say("You have the latest version.")
	default:
		u.release = r
		u.say("Version %s is available.", r.Version)
		action := "Open Download Page"
		if r.Self {
			action = "Update Now"
		}
		u.button.Set(components.IconUpdate, action, style.Green)
	}
}

func (u *updates) install(r *update.Release) {
	err := r.Download(func(part float64) {
		fyne.Do(func() { u.say("Downloading... %.0f%%", part*100) })
	})
	if err == nil {
		protecting := false
		fyne.DoAndWait(func() {
			u.say("Installing. Click Guardian opens again by itself.")
			protecting = u.cb.Protecting()
		})
		err = r.Install(protecting)
	}
	fyne.Do(func() {
		if err == nil {
			u.cb.Quit()
			return
		}
		fyne.LogError("Could not update", err)
		if errors.Is(err, update.ErrNotGenuine) {
			u.refused()
			return
		}
		u.failed()
	})
}

// refused doesn't offer the download page, which would lead to the same file.
func (u *updates) refused() {
	u.busy = false
	u.release = nil
	u.say("Could not verify the update, so it was not installed.")
	u.button.Set(components.IconUpdate, "Check for Updates", style.Raised)
}

// failed leaves the update to the user.
func (u *updates) failed() {
	u.busy = false
	u.release = &update.Release{}
	u.say("Could not update. Please download it instead.")
	u.button.Set(components.IconUpdate, "Open Download Page", style.Green)
}

// downloadPage is the website's page, at the part for this system.
func downloadPage() string {
	if runtime.GOOS == "darwin" {
		return downloads + "#macos"
	}
	return downloads + "#" + runtime.GOOS
}
