package components

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"click-guardian/internal/gui/style"
)

// ActionButton is the main button. It fades between colours.
type ActionButton struct {
	widget.BaseWidget
	OnTapped func()

	back    *canvas.Rectangle
	label   *canvas.Text
	base    color.NRGBA
	anim    *fyne.Animation
	hovered bool
	focused bool
	min     fyne.Size
}

// NewActionButton creates a button with the given text and colour.
func NewActionButton(text string, c color.NRGBA, tapped func()) *ActionButton {
	b := &ActionButton{OnTapped: tapped, back: canvas.NewRectangle(c), label: canvas.NewText(text, style.Text), base: c}
	b.min = fyne.NewSize(176, 34)
	b.back.CornerRadius = 5
	b.label.Alignment = fyne.TextAlignCenter
	b.label.TextStyle.Bold = true
	b.label.TextSize = 14
	b.ExtendBaseWidget(b)
	return b
}

// Set changes the text and fades to a new colour.
func (b *ActionButton) Set(text string, c color.NRGBA) {
	b.label.Text = text
	b.label.Refresh()
	b.base = c
	b.restyle()
}

func (b *ActionButton) restyle() {
	target := b.base
	if b.hovered {
		target = style.Mix(target, style.Text, 0.07)
	}
	b.back.StrokeWidth, b.back.StrokeColor = 1, style.WithAlpha(style.Text, 0x14)
	if b.focused {
		b.back.StrokeWidth, b.back.StrokeColor = 2, style.WithAlpha(style.Text, 0xb0)
	}
	from, _ := b.back.FillColor.(color.NRGBA)
	if b.anim != nil {
		b.anim.Stop()
	}
	b.anim = style.Animate(180*time.Millisecond, func(t float32) {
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
func (b *ActionButton) MouseOut()                      { b.hovered = false; b.restyle() }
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
	return widget.NewSimpleRenderer(&fyne.Container{Layout: fill{}, Objects: []fyne.CanvasObject{b.back, b.label}})
}

// fill stretches every object over the whole area.
type fill struct{}

func (fill) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }
func (fill) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, o := range objects {
		o.Resize(size)
		o.Move(fyne.NewPos(0, 0))
	}
}
