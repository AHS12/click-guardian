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

// About builds the about page.
func About() fyne.CanvasObject {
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
	details.Add(detail("Made by", info.BuildBy))
	details.Add(detail("License", "GNU GPL v3.0"))

	desc := widget.NewLabel(info.Description)
	desc.Wrapping = fyne.TextWrapWord
	desc.Alignment = fyne.TextAlignCenter

	repo, _ := url.Parse("https://github.com/ahs12/click-guardian")
	return container.NewVBox(
		container.NewCenter(logo),
		line("Click Guardian", 21, style.Text, true),
		line(fmt.Sprintf("Version %s", info.Version), 13, style.Muted, false),
		desc,
		components.NewCard(details),
		container.NewCenter(widget.NewHyperlink("GitHub Repository", repo)),
		line(info.Copyright, 12, style.Muted, false),
	)
}

func detail(name, value string) fyne.CanvasObject {
	n, v := canvas.NewText(name, style.Muted), canvas.NewText(value, style.Text)
	n.TextSize, v.TextSize = 13, 13
	return container.New(layout.NewCustomPaddedLayout(3, 3, 0, 0), container.NewHBox(n, layout.NewSpacer(), v))
}
