package components

import (
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"click-guardian/internal/gui/style"
)

const (
	counterWidth   = 128
	counterMaxText = 52
	counterHeight  = 62
)

// Counter shows a number whose digits roll when it changes. Long numbers get smaller
// text so they always fit inside the ring.
type Counter struct {
	widget.BaseWidget
	box      *fyne.Container
	value    int
	anim     *fyne.Animation
	textSize float32
	alpha    float32
	redraw   func() // draws the current frame again
}

// NewCounter creates a counter at zero.
func NewCounter() *Counter {
	c := &Counter{box: &fyne.Container{}, alpha: 1}
	c.show(0, 0, 1)
	c.ExtendBaseWidget(c)
	return c
}

// SetValue rolls the digits that differ to the new number.
func (c *Counter) SetValue(v int) {
	if v == c.value {
		return
	}
	old := c.value
	c.value = v
	if c.anim != nil {
		c.anim.Stop()
	}
	c.anim = style.Animate(320*time.Millisecond, func(t float32) { c.show(old, v, t) })
}

// SetAlpha fades the whole number.
func (c *Counter) SetAlpha(a float32) {
	c.alpha = a
	c.redraw()
}

// fitText returns the largest text size at which s fits the counter. Glyph widths are
// rounded to whole pixels, so sizes are measured rather than calculated.
func fitText(s string) float32 {
	size := float32(counterMaxText)
	for size > 8 && fyne.MeasureText("0", size, fyne.TextStyle{Bold: true}).Width*float32(len(s)) > counterWidth {
		size--
	}
	return size
}

func (c *Counter) show(from, to int, t float32) {
	c.redraw = func() { c.show(from, to, t) }
	oldText, newText := strconv.Itoa(from), strconv.Itoa(to)
	c.textSize = fitText(newText)
	bold := fyne.TextStyle{Bold: true}
	cell := fyne.MeasureText("0", c.textSize, bold)
	left := (counterWidth - cell.Width*float32(len(newText))) / 2
	top := (counterHeight - cell.Height) / 2

	c.box.Objects = c.box.Objects[:0]
	digit := func(col int, ch string, shift, alpha float32) {
		if alpha <= 0 {
			return
		}
		txt := canvas.NewText(ch, style.WithAlpha(style.Text, uint8(255*style.Shade(alpha*c.alpha))))
		txt.TextStyle, txt.TextSize, txt.Alignment = bold, c.textSize, fyne.TextAlignCenter
		txt.Resize(cell)
		txt.Move(fyne.NewPos(left+cell.Width*float32(col), top+shift*cell.Height*0.3))
		c.box.Objects = append(c.box.Objects, txt)
	}
	for i := range newText {
		ch, before := newText[i:i+1], ""
		if j := i - len(newText) + len(oldText); j >= 0 {
			before = oldText[j : j+1]
		}
		if ch == before || t >= 1 {
			digit(i, ch, 0, 1)
			continue
		}
		digit(i, before, -t, 1-2*t) // gone before it can reach the caption
		digit(i, ch, 1-t, t)
	}
	c.box.Refresh()
}

func (c *Counter) MinSize() fyne.Size { return fyne.NewSize(counterWidth, counterHeight) }

func (c *Counter) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(c.box) }
