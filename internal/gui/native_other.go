//go:build !windows

package gui

import "fyne.io/fyne/v2"

func styleTitleBar(fyne.Window) bool { return true }
func isMinimized(fyne.Window) bool   { return false }
func restore(fyne.Window)            {}

func pointerOver(fyne.Window) bool { return false }
