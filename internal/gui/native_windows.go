//go:build windows

package gui

import (
	"image/color"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
	"golang.org/x/sys/windows"

	"click-guardian/internal/gui/style"
)

var (
	procDwmSetWindowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	user32                    = windows.NewLazySystemDLL("user32.dll")
	procIsIconic              = user32.NewProc("IsIconic")
	procShowWindow            = user32.NewProc("ShowWindow")
	procGetCursorPos          = user32.NewProc("GetCursorPos")
	procWindowFromPoint       = user32.NewProc("WindowFromPoint")
)

const (
	dwmwaUseImmersiveDarkMode = 20
	dwmwaCaptionColor         = 35 // Windows 11; older versions ignore it
	dwmwaTextColor            = 36 // Windows 11; older versions ignore it

	swRestore = 9
)

// styleTitleBar gives the title bar the window's own colour. It reports false if the
// native window does not exist yet.
func styleTitleBar(w fyne.Window) (done bool) {
	withHandle(w, func(hwnd uintptr) {
		done = true
		if procDwmSetWindowAttribute.Find() != nil {
			return
		}
		set := func(attribute uintptr, value uint32) {
			procDwmSetWindowAttribute.Call(hwnd, attribute, uintptr(unsafe.Pointer(&value)), unsafe.Sizeof(value))
		}
		set(dwmwaUseImmersiveDarkMode, 1)
		set(dwmwaCaptionColor, colorRef(style.Background))
		set(dwmwaTextColor, colorRef(style.Text))
	})
	return done
}

// isMinimized reports whether the window is minimized to the taskbar.
func isMinimized(w fyne.Window) (minimized bool) {
	withHandle(w, func(hwnd uintptr) {
		r, _, _ := procIsIconic.Call(hwnd)
		minimized = r != 0
	})
	return minimized
}

// pointerOver reports whether the mouse is over the window.
func pointerOver(w fyne.Window) (over bool) {
	withHandle(w, func(hwnd uintptr) {
		var at uint64 // a POINT, which WindowFromPoint wants by value
		procGetCursorPos.Call(uintptr(unsafe.Pointer(&at)))
		under, _, _ := procWindowFromPoint.Call(uintptr(at))
		over = under == hwnd
	})
	return over
}

// restore brings a minimized window back, which showing it does not do.
func restore(w fyne.Window) {
	if isMinimized(w) {
		withHandle(w, func(hwnd uintptr) { procShowWindow.Call(hwnd, swRestore) })
	}
}

// withHandle runs f with the native window, if it exists yet.
func withHandle(w fyne.Window, f func(hwnd uintptr)) {
	if native, ok := w.(driver.NativeWindow); ok {
		native.RunNative(func(ctx any) {
			if c, ok := ctx.(driver.WindowsWindowContext); ok && c.HWND != 0 {
				f(c.HWND)
			}
		})
	}
}

func colorRef(c color.NRGBA) uint32 {
	return uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16
}
