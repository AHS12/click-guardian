package components

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"click-guardian/internal/gui/style"
	"click-guardian/internal/logger"
)

// ActivityList shows the log. A small dot shows the kind of each entry.
type ActivityList struct {
	Object fyne.CanvasObject

	rows   *fyne.Container
	scroll *container.Scroll
	empty  *canvas.Text
	shown  []uint64
}

// NewActivityList creates an empty list.
func NewActivityList() *ActivityList {
	l := &ActivityList{rows: container.NewVBox()}
	l.empty = canvas.NewText("No activity yet", style.Faint)
	l.empty.Alignment = fyne.TextAlignCenter
	l.empty.TextSize = 12
	l.scroll = container.NewVScroll(l.rows)
	l.Object = container.NewStack(l.scroll, container.NewCenter(l.empty))
	return l
}

// Show replaces the rows with entries, keeping the ones already on screen.
func (l *ActivityList) Show(entries []logger.Entry) {
	atEnd := l.scroll.Offset.Y >= l.rows.MinSize().Height-l.scroll.Size().Height-24

	var first uint64
	if len(entries) > 0 {
		first = entries[0].ID
	}
	drop := 0
	for drop < len(l.shown) && (len(entries) == 0 || l.shown[drop] < first) {
		drop++
	}
	l.shown = append([]uint64(nil), l.shown[drop:]...)
	l.rows.Objects = append([]fyne.CanvasObject(nil), l.rows.Objects[drop:]...)

	var last uint64
	if len(l.shown) > 0 {
		last = l.shown[len(l.shown)-1]
	}
	for _, e := range entries {
		if e.ID > last {
			l.rows.Objects = append(l.rows.Objects, newRow(e))
			l.shown = append(l.shown, e.ID)
		}
	}

	if len(l.shown) == 0 {
		l.empty.Show()
	} else {
		l.empty.Hide()
	}
	l.rows.Refresh()
	l.scroll.Refresh()
	if atEnd { // someone reading older rows should not be moved away from them
		l.scroll.ScrollToBottom()
	}
}

// The status colours are too dark for something as small as a dot.
var (
	dotRed   = color.NRGBA{R: 0xd0, G: 0x74, B: 0x70, A: 0xff}
	dotAmber = color.NRGBA{R: 0xcc, G: 0x9c, B: 0x55, A: 0xff}
)

func kindColor(k logger.Kind) color.NRGBA {
	switch k {
	case logger.Allowed:
		return style.Highlight
	case logger.Blocked, logger.Error:
		return dotRed
	case logger.Warning:
		return dotAmber
	}
	return style.Faint
}

func newRow(e logger.Entry) fyne.CanvasObject {
	c := kindColor(e.Kind)

	dot := canvas.NewCircle(c)
	stamp := canvas.NewText(e.Time.Format("15:04:05"), style.Muted)
	stamp.TextSize = 12

	text := widget.NewLabel(e.Text)
	text.SizeName = theme.SizeNameCaptionText
	text.Wrapping = fyne.TextWrapWord

	left := container.New(rowMarks{}, dot, stamp)
	return container.NewBorder(nil, nil, left, nil, container.NewThemeOverride(text, style.Compact{}))
}

// rowMarks places the dot and time level with the first line of text.
type rowMarks struct{}

func (rowMarks) MinSize(o []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(18+o[1].MinSize().Width+4, 18)
}

func (rowMarks) Layout(o []fyne.CanvasObject, _ fyne.Size) {
	const line = 19
	o[0].Resize(fyne.NewSquareSize(6))
	o[0].Move(fyne.NewPos(6, (line-6)/2))
	h := o[1].MinSize()
	o[1].Resize(h)
	o[1].Move(fyne.NewPos(18, (line-h.Height)/2))
}
