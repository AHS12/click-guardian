package components

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"click-guardian/internal/gui/style"
)

// Pages shows a main page and lets panels slide in over it.
type Pages struct {
	Object    *fyne.Container
	OnChanged func(open bool) // told when a panel opens or has fully closed

	main  fyne.CanvasObject
	panel fyne.CanvasObject
	slide *slideLayout
	anim  *fyne.Animation
}

// NewPages creates the stack around the main page.
func NewPages(main fyne.CanvasObject) *Pages {
	p := &Pages{main: main, slide: &slideLayout{offset: 1}}
	p.Object = container.New(p.slide, main)
	return p
}

// Panel is a page that can be opened again and again. Fyne holds on to the text of pages it
// has drawn, so using one again saves memory.
type Panel struct {
	object fyne.CanvasObject
	body   *container.Scroll
}

// NewPanel creates a panel with a title and a back button.
func (p *Pages) NewPanel(title string, content fyne.CanvasObject) *Panel {
	heading := canvas.NewText(title, style.Text)
	heading.TextStyle.Bold = true
	heading.TextSize = 18
	back := NewIconButton(GlyphBack, "", p.Close)

	header := container.NewHBox(back, container.NewCenter(heading), layout.NewSpacer())
	body := container.NewVScroll(container.NewPadded(content))
	return &Panel{
		object: container.NewStack(newBlocker(), container.NewPadded(container.NewBorder(header, nil, nil, nil, body))),
		body:   body,
	}
}

// Open slides in a panel, unless one is open.
func (p *Pages) Open(panel *Panel) {
	if p.panel != nil {
		return
	}
	panel.body.ScrollToTop()
	p.panel = panel.object
	p.Object.Objects = []fyne.CanvasObject{p.main, p.panel}
	p.changed(true)
	p.run(1, 0, func() { p.main.Hide() })
}

// Close slides the panel away.
func (p *Pages) Close() {
	if p.panel == nil {
		return
	}
	p.main.Show()
	p.panel = nil
	p.run(p.slide.offset, 1, func() {
		p.Object.Objects = []fyne.CanvasObject{p.main}
		p.Object.Refresh()
		p.changed(false)
	})
}

func (p *Pages) changed(open bool) {
	if p.OnChanged != nil {
		p.OnChanged(open)
	}
}

func (p *Pages) run(from, to float32, done func()) {
	if p.anim != nil {
		p.anim.Stop()
	}
	p.slide.offset = from
	p.Object.Refresh()
	p.anim = style.Animate(300*time.Millisecond, func(t float32) {
		p.slide.offset = from + (to-from)*t
		p.slide.Layout(p.Object.Objects, p.Object.Size())
		canvas.Refresh(p.Object)
		if t >= 1 {
			done()
		}
	})
}

type slideLayout struct{ offset float32 }

func (s *slideLayout) MinSize(o []fyne.CanvasObject) fyne.Size { return o[0].MinSize() }

func (s *slideLayout) Layout(o []fyne.CanvasObject, size fyne.Size) {
	o[0].Resize(size)
	o[0].Move(fyne.NewPos(-24*(1-s.offset), 0)) // the page behind drifts a little
	if len(o) > 1 {
		o[1].Resize(size)
		o[1].Move(fyne.NewPos(size.Width*s.offset, 0))
	}
}

// blocker is a solid background that keeps clicks from reaching the page behind.
type blocker struct{ widget.BaseWidget }

func newBlocker() *blocker {
	b := &blocker{}
	b.ExtendBaseWidget(b)
	return b
}

func (b *blocker) Tapped(*fyne.PointEvent)        {}
func (b *blocker) Scrolled(*fyne.ScrollEvent)     {}
func (b *blocker) MouseIn(*desktop.MouseEvent)    {}
func (b *blocker) MouseMoved(*desktop.MouseEvent) {}
func (b *blocker) MouseOut()                      {}
func (b *blocker) CreateRenderer() fyne.WidgetRenderer {
	back := canvas.NewRectangle(style.Background)
	back.Shadow = canvas.Shadow{Color: color.NRGBA{A: 0x80}, BlurRadius: 24} // seen while the panel slides
	return widget.NewSimpleRenderer(back)
}

// NewCard puts content on a rounded card.
func NewCard(content fyne.CanvasObject) *fyne.Container {
	back := canvas.NewRectangle(style.Card)
	back.CornerRadius = 6
	back.StrokeColor, back.StrokeWidth = style.CardBorder, 1
	return container.NewStack(back, container.New(layout.NewCustomPaddedLayout(10, 10, 14, 14), content))
}

// NewHeading creates a small bold title.
func NewHeading(text string) *canvas.Text {
	t := canvas.NewText(text, style.Text)
	t.TextStyle.Bold = true
	t.TextSize = 14
	return t
}

// NewNote creates wrapped, quiet text.
func NewNote(text string) fyne.CanvasObject {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	l.SizeName = theme.SizeNameCaptionText
	return container.NewThemeOverride(l, style.Note{})
}

// NewValueSlider creates a titled slider with its value shown on the right.
func NewValueSlider(title string, lo, hi, step, value float64, format func(float64) string, changed func(float64)) (*widget.Slider, fyne.CanvasObject) {
	name := canvas.NewText(title, style.Text)
	name.TextSize = 14
	val := canvas.NewText(format(value), style.Muted)
	val.TextSize = 14

	s := widget.NewSlider(lo, hi)
	s.Step, s.Value = step, value
	s.OnChanged = func(v float64) {
		val.Text = format(v)
		val.Refresh()
		changed(v)
	}
	return s, container.NewVBox(
		container.NewHBox(name, layout.NewSpacer(), val),
		container.NewThemeOverride(s, style.Accent{}),
	)
}
