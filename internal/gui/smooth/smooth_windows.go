package smooth

import (
	"reflect"
	"unsafe"

	"fyne.io/fyne/v2"
	"github.com/go-gl/glfw/v3.4/glfw"
	"golang.org/x/sys/windows"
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

var procDwmFlush = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmFlush")

// Start makes a pacer for a window, off until SetActive or For. Call it once the app is running.
func Start(w fyne.Window) *Pacer {
	p := &Pacer{wake: make(chan struct{}, 1)}
	driver := reflect.ValueOf(fyne.CurrentApp().Driver())
	if driver.Kind() != reflect.Pointer || driver.Type().Elem().Name() != "gLDriver" || procDwmFlush.Find() != nil {
		return p
	}
	animation := driver.Elem().FieldByName("animation")
	if !animation.IsValid() || animation.Type().String() != "animation.Runner" {
		return p
	}
	if gl, ok := w.(interface{ RunWithContext(func()) }); ok {
		// The graphics driver would wait for the screen as well, and hold up the next frame.
		// Windows itself keeps a window's picture from tearing.
		gl.RunWithContext(func() { glfw.SwapInterval(0) })
	}
	d, runner := driver.UnsafePointer(), unsafe.Pointer(animation.UnsafeAddr())
	go p.run(func() bool {
		r, _, _ := procDwmFlush.Call() // returns when Windows has put the next picture together
		return r == 0
	}, func() {
		fyne.DoAndWait(func() {
			if p.ended.Load() {
				return
			}
			pollEvents(d)
			tickAnimations(runner)
			drawSingleFrame(d)
		})
	})
	return p
}
