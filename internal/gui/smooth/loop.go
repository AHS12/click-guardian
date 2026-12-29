package smooth

import (
	"reflect"
	"unsafe"

	"fyne.io/fyne/v2"
)

// These are the three steps of Fyne's own loop (internal/driver/glfw/loop.go), which has no
// setting for its speed. They are tied to the Fyne version in go.mod: when updating Fyne,
// check that its loop still does the same. Its own 60 frames go on beside these.

//go:linkname pollEvents fyne.io/fyne/v2/internal/driver/glfw.(*gLDriver).pollEvents
func pollEvents(driver unsafe.Pointer)

//go:linkname drawSingleFrame fyne.io/fyne/v2/internal/driver/glfw.(*gLDriver).drawSingleFrame
func drawSingleFrame(driver unsafe.Pointer)

//go:linkname tickAnimations fyne.io/fyne/v2/internal/animation.(*Runner).TickAnimations
func tickAnimations(runner unsafe.Pointer)

// findLoop returns what draws one frame, to be called on Fyne's own thread, or nil if this
// Fyne isn't the one we know.
func findLoop() func() {
	driver := reflect.ValueOf(fyne.CurrentApp().Driver())
	if driver.Kind() != reflect.Pointer || driver.Type().Elem().Name() != "gLDriver" {
		return nil
	}
	animation := driver.Elem().FieldByName("animation")
	if !animation.IsValid() || animation.Type().String() != "animation.Runner" {
		return nil
	}
	d, runner := driver.UnsafePointer(), unsafe.Pointer(animation.UnsafeAddr())
	return func() {
		pollEvents(d)
		tickAnimations(runner)
		drawSingleFrame(d)
	}
}
