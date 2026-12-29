package components

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"click-guardian/internal/gui/style"
)

const (
	iconButtonSize = 36
	iconSize       = 17
	tipDelay       = 500 * time.Millisecond
)

// Glyph is an icon from Windows' icon font, with a Fyne icon for when there is no such font.
type Glyph struct {
	Symbol   string
	Fallback fyne.ThemeIconName
}

var (
	GlyphSettings = Glyph{"\uE713", theme.IconNameSettings}
	GlyphInfo     = Glyph{"\uE946", theme.IconNameInfo}
	GlyphBack     = Glyph{"\uE72B", theme.IconNameNavigateBack}
)

// IconButton is a quiet button that shows its name below it when the mouse rests on it.
type IconButton struct {
	widget.BaseWidget
	OnTapped func()

	back    *canvas.Rectangle
	symbol  *canvas.Text  // nil when the icon font is missing
	picture *canvas.Image // used instead of symbol
	tip     *canvas.Text
	tipBack *canvas.Rectangle

	level            float32 // how far the hover look has faded in
	hovered, focused bool
	anim             *fyne.Animation
	timer            *time.Timer
}

// NewIconButton creates a button. The name may be empty if the icon needs no explanation.
func NewIconButton(g Glyph, name string, tapped func()) *IconButton {
	b := &IconButton{
		OnTapped: tapped,
		back:     canvas.NewRectangle(style.WithAlpha(style.Text, 0)),
		tip:      canvas.NewText(name, style.Text),
		tipBack:  canvas.NewRectangle(style.Raised),
	}
	b.back.CornerRadius = 5
	b.tip.TextSize = 12
	b.tip.Alignment = fyne.TextAlignCenter
	b.tipBack.CornerRadius = 4
	b.tipBack.StrokeWidth, b.tipBack.StrokeColor = 1, style.WithAlpha(style.Text, 0x18)
	b.tipBack.Shadow = canvas.Shadow{Color: color.NRGBA{A: 0x60}, BlurRadius: 8, Offset: fyne.NewPos(0, 2)}
	b.tip.Hide()
	b.tipBack.Hide()

	if font := style.IconFont(); font != nil {
		b.symbol = canvas.NewText(g.Symbol, style.Muted)
		b.symbol.FontSource = font
		b.symbol.TextSize = iconSize
		b.symbol.Alignment = fyne.TextAlignCenter
	} else {
		b.picture = canvas.NewImageFromResource(theme.Icon(g.Fallback))
		b.picture.FillMode = canvas.ImageFillContain
	}
	b.ExtendBaseWidget(b)
	return b
}

func (b *IconButton) restyle() {
	from, to := b.level, float32(0)
	if b.hovered {
		to = 1
	}
	b.back.StrokeWidth, b.back.StrokeColor = 0, nil
	if b.focused {
		b.back.StrokeWidth, b.back.StrokeColor = 2, style.WithAlpha(style.Text, 0xb0)
	}
	if b.anim != nil {
		b.anim.Stop()
	}
	b.anim = style.Animate(140*time.Millisecond, func(t float32) {
		b.level = from + (to-from)*t
		b.back.FillColor = style.WithAlpha(style.Text, uint8(0x14*b.level))
		b.back.Refresh()
		if b.symbol != nil {
			b.symbol.Color = style.Mix(style.Muted, style.Text, style.Shade(b.level))
			b.symbol.Refresh()
		}
	})
}

func (b *IconButton) showTip(on bool) {
	if on && b.tip.Text != "" {
		b.tipBack.Show()
		b.tip.Show()
	} else {
		b.tip.Hide()
		b.tipBack.Hide()
	}
}

func (b *IconButton) MouseIn(*desktop.MouseEvent) {
	b.hovered = true
	b.restyle()
	b.timer = time.AfterFunc(tipDelay, func() {
		fyne.Do(func() { b.showTip(b.hovered) })
	})
}

func (b *IconButton) MouseMoved(*desktop.MouseEvent) {}

func (b *IconButton) MouseOut() {
	b.hovered = false
	if b.timer != nil {
		b.timer.Stop()
	}
	b.showTip(false)
	b.restyle()
}

func (b *IconButton) Tapped(*fyne.PointEvent) {
	b.MouseOut() // the page that opens covers the button, so it may never see the mouse leave
	if b.OnTapped != nil {
		b.OnTapped()
	}
}

func (b *IconButton) Cursor() desktop.Cursor { return desktop.PointerCursor }
func (b *IconButton) FocusGained()           { b.focused = true; b.restyle() }
func (b *IconButton) FocusLost()             { b.focused = false; b.restyle() }
func (b *IconButton) TypedRune(rune)         {}
func (b *IconButton) MinSize() fyne.Size     { return fyne.NewSquareSize(iconButtonSize) }

func (b *IconButton) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeySpace || e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
		b.Tapped(nil)
	}
}

func (b *IconButton) CreateRenderer() fyne.WidgetRenderer {
	var icon fyne.CanvasObject = b.picture
	if b.symbol != nil {
		icon = b.symbol
	}
	return widget.NewSimpleRenderer(&fyne.Container{
		Layout:  iconLayout{},
		Objects: []fyne.CanvasObject{b.back, icon, b.tipBack, b.tip},
	})
}

type iconLayout struct{}

func (iconLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSquareSize(iconButtonSize) }

func (iconLayout) Layout(o []fyne.CanvasObject, size fyne.Size) {
	o[0].Resize(size)
	o[0].Move(fyne.NewPos(0, 0))
	icon := fyne.NewSize(size.Width, o[1].MinSize().Height)
	if _, ok := o[1].(*canvas.Image); ok {
		icon = fyne.NewSquareSize(iconSize + 2)
	}
	o[1].Resize(icon)
	o[1].Move(fyne.NewPos((size.Width-icon.Width)/2, (size.Height-icon.Height)/2))

	// The name hangs below the button, in line with its right edge so it stays in the window
	tip := o[3].MinSize().Add(fyne.NewSize(16, 8))
	at := fyne.NewPos(size.Width-tip.Width, size.Height+4)
	for _, x := range o[2:] {
		x.Resize(tip)
		x.Move(at)
	}
}
