package components

import (
	"image/color"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"click-guardian/internal/gui/style"
)

const (
	actionIconSize = 12
	actionIconGap  = 9
)

// ActionIcon is the small picture before the main button's text.
type ActionIcon struct{ res fyne.Resource }

var (
	IconStart  = actionIcon("start", "#f1f3f5", "M3.2 1.6 L10.6 6 L3.2 10.4 Z")
	IconUpdate = actionIcon("update", "#f1f3f5", "M5 2 H7 V6 H9.4 L6 9.8 L2.6 6 H5 Z")
	IconStop   = actionIcon("stop", "#e08a84", "M2.2 2.2 H9.8 V9.8 H2.2 Z")
)

// actionIcon draws a filled shape with rounded corners, 12 by 12.
func actionIcon(name, colour, path string) ActionIcon {
	return ActionIcon{fyne.NewStaticResource("action-"+name+".svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12"><path d="`+
		path+`" fill="`+colour+`" stroke="`+colour+`" stroke-width="2" stroke-linejoin="round"/></svg>`))}
}

// ActionButton is the main button. It fades between colours.
type ActionButton struct {
	widget.BaseWidget
	OnTapped func()

	back    *canvas.Rectangle
	icon    *canvas.Image
	label   *canvas.Text
	content *fyne.Container
	base    color.NRGBA
	anim    *fyne.Animation
	hovered bool
	focused bool
	pressed bool
	min     fyne.Size
}

// NewActionButton creates a button with the given icon, text and colour.
func NewActionButton(icon ActionIcon, text string, c color.NRGBA, tapped func()) *ActionButton {
	b := &ActionButton{OnTapped: tapped, back: canvas.NewRectangle(c), icon: canvas.NewImageFromResource(icon.res), label: canvas.NewText(text, style.Text), base: c}
	b.min = fyne.NewSize(190, 38)
	b.back.CornerRadius = 6
	b.icon.FillMode = canvas.ImageFillContain
	b.label.TextStyle.Bold = true
	b.label.TextSize = 14
	b.content = container.New(actionLayout{}, b.back, b.icon, b.label)
	b.ExtendBaseWidget(b)
	return b
}

// Set changes the icon and text and fades to a new colour.
func (b *ActionButton) Set(icon ActionIcon, text string, c color.NRGBA) {
	if b.label.Text != text {
		b.icon.Resource = icon.res
		b.icon.Refresh()
		b.label.Text = text
		b.content.Refresh()
	}
	b.base = c
	b.restyle()
}

func (b *ActionButton) restyle() {
	target := b.base
	switch {
	case b.pressed:
		target = style.Mix(target, style.Background, 0.25)
	case b.hovered:
		target = style.Mix(target, style.Text, 0.08)
	}
	b.back.StrokeWidth, b.back.StrokeColor = 1, style.WithAlpha(style.Text, 0x1c)
	if b.focused {
		b.back.StrokeWidth, b.back.StrokeColor = 2, style.WithAlpha(style.Text, 0xb0)
	}
	from, _ := b.back.FillColor.(color.NRGBA)
	if b.anim != nil {
		b.anim.Stop()
	}
	d := 180 * time.Millisecond
	if b.pressed {
		d = 60 * time.Millisecond
	}
	b.anim = style.Animate(d, func(t float32) {
		b.back.FillColor = style.Mix(from, target, t)
		b.back.Refresh()
	})
}

func (b *ActionButton) Tapped(*fyne.PointEvent) {
	if b.OnTapped != nil {
		b.OnTapped()
	}
}

func (b *ActionButton) MouseIn(*desktop.MouseEvent)    { b.hovered = true; b.restyle() }
func (b *ActionButton) MouseMoved(*desktop.MouseEvent) {}
func (b *ActionButton) MouseOut()                      { b.hovered, b.pressed = false, false; b.restyle() }
func (b *ActionButton) MouseDown(*desktop.MouseEvent)  { b.pressed = true; b.restyle() }
func (b *ActionButton) MouseUp(*desktop.MouseEvent)    { b.pressed = false; b.restyle() }
func (b *ActionButton) Cursor() desktop.Cursor         { return desktop.PointerCursor }
func (b *ActionButton) FocusGained()                   { b.focused = true; b.restyle() }
func (b *ActionButton) FocusLost()                     { b.focused = false; b.restyle() }
func (b *ActionButton) TypedRune(rune)                 {}
func (b *ActionButton) MinSize() fyne.Size             { return b.min }

func (b *ActionButton) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeySpace || e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
		b.Tapped(nil)
	}
}

func (b *ActionButton) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(b.content)
}

// actionLayout centres the icon and the text together.
type actionLayout struct{}

func (actionLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }
func (actionLayout) Layout(o []fyne.CanvasObject, size fyne.Size) {
	o[0].Resize(size)
	o[0].Move(fyne.NewPos(0, 0))
	icon, label := o[1], o[2].(*canvas.Text)
	text := label.MinSize()
	x := (size.Width - actionIconSize - actionIconGap - text.Width) / 2
	icon.Resize(fyne.NewSquareSize(actionIconSize))
	icon.Move(fyne.NewPos(x, (size.Height-actionIconSize)/2))
	label.Resize(text)
	label.Move(fyne.NewPos(x+actionIconSize+actionIconGap, centredTop(label, size.Height)))
}

// centredTop returns where to put a text so that its capital letters are in the middle.
// Fonts leave more room above the letters than below, so centring the text as a whole
// makes it look too low.
func centredTop(t *canvas.Text, height float32) float32 {
	const capitals = 0.7 // of the text size, in the fonts used here
	_, baseline := fyne.CurrentApp().Driver().RenderedTextSize(t.Text, t.TextSize, t.TextStyle, t.FontSource)
	// Fyne draws the baseline on the next whole pixel
	scale := float32(1)
	if c := fyne.CurrentApp().Driver().CanvasForObject(t); c != nil {
		scale = c.Scale()
	}
	baseline = float32(math.Ceil(float64(baseline*scale))) / scale
	return (height+capitals*t.TextSize)/2 - baseline
}
