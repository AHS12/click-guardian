package style

import (
	"os"
	"path/filepath"
	"sync"

	"fyne.io/fyne/v2"
)

// systemFonts are Windows' own interface fonts. They are nil on other systems, or if
// they cannot be read, and then Fyne's font is used.
var systemFonts = sync.OnceValue(func() (f struct{ regular, bold, icons fyne.Resource }) {
	root := os.Getenv("WINDIR")
	if root == "" {
		return f
	}
	load := func(name string) fyne.Resource {
		data, err := os.ReadFile(filepath.Join(root, "Fonts", name))
		if err != nil {
			return nil
		}
		return fyne.NewStaticResource(name, data)
	}
	regular, bold := load("segoeui.ttf"), load("seguisb.ttf")
	if regular != nil && bold != nil {
		f.regular, f.bold = regular, bold
	}
	if f.icons = load("SegoeIcons.ttf"); f.icons == nil { // Windows 11
		f.icons = load("segmdl2.ttf") // Windows 10
	}
	return f
})

// IconFont is Windows' icon font, or nil if there is none.
func IconFont() fyne.Resource { return systemFonts().icons }
