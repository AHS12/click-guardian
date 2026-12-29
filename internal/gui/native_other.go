//go:build !windows

package gui

import (
	"fyne.io/fyne/v2"
	"github.com/go-gl/glfw/v3.4/glfw"
)

func styleTitleBar(fyne.Window) bool { return true }
func isMinimized(fyne.Window) bool   { return false }
func restore(fyne.Window)            {}

// pointerOver reports whether the mouse is over the window.
func pointerOver(w fyne.Window) (over bool) {
	if gl, ok := w.(interface{ RunWithContext(func()) }); ok {
		gl.RunWithContext(func() {
			if window := glfw.GetCurrentContext(); window != nil {
				over = window.GetAttrib(glfw.Hovered) == glfw.True
			}
		})
	}
	return over
}
