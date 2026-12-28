//go:build !windows

package smooth

import "fyne.io/fyne/v2"

// Start returns a pacer that does nothing: elsewhere the window has Fyne's 60 frames.
func Start(fyne.Window) *Pacer { return &Pacer{wake: make(chan struct{}, 1)} }
