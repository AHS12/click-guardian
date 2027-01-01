package panels

import (
	"fmt"
	"image/color"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"click-guardian/internal/gui/components"
	"click-guardian/internal/gui/resources"
	"click-guardian/internal/gui/style"
	"click-guardian/internal/version"
)

const (
	website   = "https://click-guardian.ahs12.xyz/"
	docs      = "https://click-guardian.ahs12.xyz/docs/"
	downloads = "https://click-guardian.ahs12.xyz/download/"
	source    = "https://github.com/AHS12/click-guardian"
	portfolio = "https://www.ahs12.xyz/"
)

// AboutCallbacks are what an update needs from the window.
type AboutCallbacks struct {
	Protecting func() bool // protection is on, or waits for permission
	Quit       func()      // ends the window
	Failed     bool        // an update was just undone
}

// About builds the about page.
func About(cb AboutCallbacks) fyne.CanvasObject {
	info := version.GetAppInfo()

	logo := canvas.NewImageFromResource(resources.GetAppIcon())
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSquareSize(96))

	line := func(s string, size float32, c color.Color, bold bool) fyne.CanvasObject {
		t := canvas.NewText(s, c)
		t.TextSize, t.TextStyle.Bold, t.Alignment = size, bold, fyne.TextAlignCenter
		return t
	}

	details := container.NewVBox(
		detail("Platform", info.Platform+" "+info.Arch),
		detail("Go", info.GoVersion),
	)
	if info.BuildTime != "unknown" && info.GitCommit != "unknown" {
		details.Add(detail("Built", info.BuildTime))
		details.Add(detail("Commit", info.GitCommit[:min(len(info.GitCommit), 8)]))
	}
	details.Add(detailOf("Made by", container.New(layout.NewCustomPaddedLayout(-8, -8, 0, -8), link(info.BuildBy, portfolio))))
	details.Add(detail("License", "GNU GPL v3.0"))

	desc := widget.NewLabel(info.Description)
	desc.Wrapping = fyne.TextWrapWord
	desc.Alignment = fyne.TextAlignCenter

	return container.NewVBox(
		container.NewCenter(logo),
		line("Click Guardian", 21, style.Text, true),
		line(fmt.Sprintf("Version %s", info.Version), 13, style.Muted, false),
		container.New(layout.NewCustomPaddedLayout(6, 0, 0, 0), newUpdates(cb)),
		desc,
		components.NewCard(details),
		container.NewCenter(container.NewHBox(link("Website", website), link("Docs", docs), link("GitHub", source))),
		line(info.Copyright, 12, style.Muted, false),
	)
}

func link(text, address string) *widget.Hyperlink {
	u, _ := url.Parse(address)
	return widget.NewHyperlink(text, u)
}

func detail(name, value string) fyne.CanvasObject {
	v := canvas.NewText(value, style.Text)
	v.TextSize = 13
	return detailOf(name, v)
}

func detailOf(name string, value fyne.CanvasObject) fyne.CanvasObject {
	n := canvas.NewText(name, style.Muted)
	n.TextSize = 13
	return container.New(layout.NewCustomPaddedLayout(3, 3, 0, 0), container.NewHBox(container.NewCenter(n), layout.NewSpacer(), value))
}
