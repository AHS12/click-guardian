// Package style holds the application's colours, theme and motion settings.
package style

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

var (
	Background = color.NRGBA{R: 0x13, G: 0x15, B: 0x19, A: 0xff}
	Card       = color.NRGBA{R: 0x1c, G: 0x1f, B: 0x25, A: 0xff}
	CardBorder = color.NRGBA{R: 0x2a, G: 0x2e, B: 0x36, A: 0xff}
	Raised     = color.NRGBA{R: 0x2c, G: 0x31, B: 0x3a, A: 0xff}
	Text       = color.NRGBA{R: 0xf1, G: 0xf3, B: 0xf5, A: 0xff}
	Muted      = color.NRGBA{R: 0x96, G: 0x9e, B: 0xaa, A: 0xff}
	Faint      = color.NRGBA{R: 0x5b, G: 0x62, B: 0x6d, A: 0xff}

	// Green, Red and Amber are the active, stopped and failed colours. They are dark
	// enough for white text.
	Green = color.NRGBA{R: 0x3a, G: 0x7d, B: 0x57, A: 0xff}
	Red   = color.NRGBA{R: 0x9c, G: 0x4a, B: 0x47, A: 0xff}
	Amber = color.NRGBA{R: 0x90, G: 0x68, B: 0x2c, A: 0xff}

	// Highlight is the lighter green of switches, sliders and links.
	Highlight = color.NRGBA{R: 0x62, G: 0xb0, B: 0x86, A: 0xff}
)

// Theme is the dark look used by the whole window, whatever the system variant is.
type Theme struct{}

func (Theme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return Background
	case theme.ColorNameForeground:
		return Text
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return Highlight
	case theme.ColorNameFocus:
		return WithAlpha(Highlight, 0x40)
	case theme.ColorNameHover:
		return WithAlpha(Text, 0x0f)
	case theme.ColorNamePressed:
		return WithAlpha(Text, 0x18)
	case theme.ColorNameDisabled:
		return Faint
	case theme.ColorNameInputBackground:
		return Raised
	case theme.ColorNameSeparator:
		return CardBorder
	case theme.ColorNameScrollBar:
		return WithAlpha(Text, 0x40)
	case theme.ColorNameScrollBarBackground, theme.ColorNameShadow:
		return color.Transparent
	}
	return theme.DefaultTheme().Color(name, theme.VariantDark)
}

func (Theme) Icon(n fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(n) }

func (Theme) Font(s fyne.TextStyle) fyne.Resource {
	f := systemFonts()
	if f.regular == nil || s.Italic || s.Monospace || s.Symbol {
		return theme.DefaultTheme().Font(s)
	}
	if s.Bold {
		return f.bold
	}
	return f.regular
}

func (Theme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameText:
		return 14
	case theme.SizeNameCaptionText:
		return 12
	case theme.SizeNameInputRadius, theme.SizeNameSelectionRadius:
		return 4
	case theme.SizeNameScrollBarSmall:
		return 3
	case theme.SizeNameScrollBar:
		return 8
	}
	return theme.DefaultTheme().Size(name)
}

// Accent is Theme with coloured sliders.
type Accent struct{ Theme }

func (a Accent) Color(name fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameForeground {
		return Highlight
	}
	return a.Theme.Color(name, v)
}

// Compact is Theme without the space widgets keep around their text.
type Compact struct{ Theme }

func (c Compact) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameInnerPadding {
		return 2
	}
	return c.Theme.Size(name)
}

// Note is Compact with quieter text.
type Note struct{ Compact }

func (n Note) Color(name fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameForeground {
		return Muted
	}
	return n.Compact.Color(name, v)
}

// WithAlpha returns c at the given opacity.
func WithAlpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}

// Mix blends from a (t = 0) to b (t = 1).
func Mix(a, b color.NRGBA, t float32) color.NRGBA {
	mix := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t) }
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: mix(a.A, b.A)}
}

// Shade rounds t for a fade of text. Fyne draws text once for each colour and keeps every
// one for a minute, so a fade uses a few shades that are the same each time.
func Shade(t float32) float32 {
	const steps = 12
	return float32(int(t*steps+0.5)) / steps
}

// Motion reports whether the user wants animations.
func Motion() bool {
	return fyne.CurrentApp() == nil || fyne.CurrentApp().Settings().ShowAnimations()
}

// decelerate starts quickly and settles gently, like Windows' own transitions.
func decelerate(t float32) float32 {
	t = 1 - t
	return 1 - t*t*t
}

// OnAnimate, if set, is told that something will be moving for a while.
var OnAnimate func(time.Duration)

// Moving announces an animation of the given length.
func Moving(d time.Duration) {
	if OnAnimate != nil {
		OnAnimate(d + 100*time.Millisecond)
	}
}

// Animate runs fn from 0 to 1 over d, or straight to 1 when animations are off.
func Animate(d time.Duration, fn func(float32)) *fyne.Animation {
	a := fyne.NewAnimation(d, fn)
	a.Curve = decelerate
	if Motion() {
		Moving(d)
		a.Start()
	} else {
		fn(1)
	}
	return a
}
