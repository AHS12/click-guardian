package components

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"
)

// Paragraph is small text that wraps to the width it gets. A widget.Label would need a
// theme of its own for this look, and Fyne loads the fonts again for each such theme.
type Paragraph struct {
	widget.BaseWidget
	text   string
	colour color.Color
	width  float32
	lines  *fyne.Container
}

const (
	paragraphText  = 12
	paragraphInset = 2
)

// NewParagraph creates text in the given colour.
func NewParagraph(text string, colour color.Color) *Paragraph {
	p := &Paragraph{text: text, colour: colour, lines: &fyne.Container{}}
	p.ExtendBaseWidget(p)
	p.wrap()
	return p
}

func textWidth(s string) float32 {
	return fyne.MeasureText(s, paragraphText, fyne.TextStyle{}).Width
}

// wrap makes one text object per line. Until the width is known it is a single line.
func (p *Paragraph) wrap() {
	lines := []string{p.text}
	if room := p.width - 2*paragraphInset; p.width > 0 {
		lines = wrapText(p.text, func(s string) bool { return textWidth(s) <= room })
	}
	p.lines.Objects = nil
	y := float32(paragraphInset)
	for _, l := range lines {
		t := canvas.NewText(l, p.colour)
		t.TextSize = paragraphText
		size := t.MinSize()
		t.Resize(size)
		t.Move(fyne.NewPos(paragraphInset, y))
		y += size.Height
		p.lines.Objects = append(p.lines.Objects, t)
	}
}

// wrapText splits text between words, or inside a word that doesn't fit on a line.
func wrapText(text string, fits func(string) bool) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		if line != "" {
			if fits(line + " " + word) {
				line += " " + word
				continue
			}
			lines = append(lines, line)
		}
		for runes := []rune(word); !fits(word) && len(runes) > 1; runes = []rune(word) {
			n := len(runes) - 1
			for n > 1 && !fits(string(runes[:n])) {
				n--
			}
			lines = append(lines, string(runes[:n]))
			word = string(runes[n:])
		}
		line = word
	}
	return append(lines, line)
}

func (p *Paragraph) Resize(size fyne.Size) {
	if size.Width != p.width {
		p.width = size.Width
		p.wrap()
		p.lines.Refresh()
	}
	p.BaseWidget.Resize(size)
}

// MinSize asks for no width, as the text wraps, and for the height of its lines.
func (p *Paragraph) MinSize() fyne.Size {
	h := float32(2 * paragraphInset)
	for _, l := range p.lines.Objects {
		h += l.Size().Height
	}
	return fyne.NewSize(paragraphText, h)
}

func (p *Paragraph) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(p.lines) }
