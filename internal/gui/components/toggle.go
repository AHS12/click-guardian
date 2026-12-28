package components

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"click-guardian/internal/gui/style"
)

const (
	toggleWidth  = 40
	toggleHeight = 20
	rowHeight    = 34
)

// Toggle is a labelled on/off switch. The whole row can be clicked.
type Toggle struct {
	widget.BaseWidget
	On        bool
	OnChanged func(bool)
	Disabled  bool

	label *canvas.Text
	track *canvas.Rectangle
	knob  *canvas.Circle
	pos   float32

	hovered, focused bool
	anim             *fyne.Animation
}

// NewToggle creates a switch in the given position.
func NewToggle(text string, on bool, changed func(bool)) *Toggle {
	t := &Toggle{
		On: on, OnChanged: changed,
		label: canvas.NewText(text, style.Text),
		track: canvas.NewRectangle(style.Raised),
		knob:  canvas.NewCircle(style.Text),
	}
	t.label.TextSize = 14
	t.track.CornerRadius = toggleHeight / 2
	if on {
		t.pos = 1
	}
	t.ExtendBaseWidget(t)
	t.place()
	return t
}

// SetOn moves the switch and reports the change.
func (t *Toggle) SetOn(on bool) {
	if t.On == on {
		return
	}
	t.On = on
	from, to := t.pos, float32(0)
	if on {
		to = 1
	}
	if t.anim != nil {
		t.anim.Stop()
	}
	t.anim = style.Animate(160*time.Millisecond, func(p float32) {
		t.pos = from + (to-from)*p
		t.place()
	})
	if t.OnChanged != nil {
		t.OnChanged(on)
	}
}

func (t *Toggle) place() {
	size := t.Size()
	x, y := size.Width-toggleWidth, (size.Height-toggleHeight)/2
	knob := float32(12)
	if t.hovered && !t.Disabled {
		knob = 14
	}
	const center = toggleHeight / 2
	t.label.Resize(fyne.NewSize(max(x, 0), size.Height))
	t.track.Resize(fyne.NewSize(toggleWidth, toggleHeight))
	t.track.Move(fyne.NewPos(x, y))
	t.track.FillColor = style.Mix(style.Card, style.Green, t.pos)
	t.track.StrokeWidth, t.track.StrokeColor = 1, style.Mix(style.Muted, style.Green, t.pos)
	if t.focused {
		t.track.StrokeWidth, t.track.StrokeColor = 2, style.Text
	}
	t.knob.FillColor = style.Mix(style.Muted, style.Text, t.pos)
	t.knob.Resize(fyne.NewSquareSize(knob))
	t.knob.Move(fyne.NewPos(x+center+t.pos*(toggleWidth-2*center)-knob/2, y+center-knob/2))
	t.label.Color = style.Text
	if t.Disabled {
		t.label.Color = style.Faint
		t.track.FillColor = style.Mix(style.Card, style.Raised, t.pos)
		t.track.StrokeColor = style.Raised
		t.knob.FillColor = style.Faint
	}
	t.label.Refresh()
	t.track.Refresh()
	t.knob.Refresh()
}

// Disable greys out the switch and ignores clicks and keys.
func (t *Toggle) Disable() {
	t.Disabled = true
	t.place()
}

func (t *Toggle) flip() {
	if !t.Disabled {
		t.SetOn(!t.On)
	}
}

func (t *Toggle) Tapped(*fyne.PointEvent) { t.flip() }
func (t *Toggle) Cursor() desktop.Cursor {
	if t.Disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}
func (t *Toggle) FocusGained()                   { t.focused = true; t.place() }
func (t *Toggle) FocusLost()                     { t.focused = false; t.place() }
func (t *Toggle) MouseIn(*desktop.MouseEvent)    { t.hovered = true; t.place() }
func (t *Toggle) MouseMoved(*desktop.MouseEvent) {}
func (t *Toggle) MouseOut()                      { t.hovered = false; t.place() }
func (t *Toggle) TypedRune(rune)                 {}
func (t *Toggle) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeySpace || e.Name == fyne.KeyReturn {
		t.flip()
	}
}

func (t *Toggle) MinSize() fyne.Size {
	return fyne.NewSize(t.label.MinSize().Width+toggleWidth+12, rowHeight)
}

func (t *Toggle) Resize(size fyne.Size) {
	t.BaseWidget.Resize(size)
	t.place()
}

func (t *Toggle) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(&fyne.Container{Objects: []fyne.CanvasObject{t.label, t.track, t.knob}})
}
