package smooth

import (
	"fyne.io/fyne/v2"
	"github.com/go-gl/glfw/v3.4/glfw"
	"golang.org/x/sys/windows"
)

var procDwmFlush = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmFlush")

// Start makes a pacer for a window, off until SetActive or For. Call it once the app is running.
func Start(w fyne.Window) *Pacer {
	p := &Pacer{wake: make(chan struct{}, 1)}
	draw := findLoop()
	if draw == nil || procDwmFlush.Find() != nil {
		return p
	}
	if gl, ok := w.(interface{ RunWithContext(func()) }); ok {
		// The graphics driver would wait for the screen as well, and hold up the next frame.
		// Windows itself keeps a window's picture from tearing.
		gl.RunWithContext(func() { glfw.SwapInterval(0) })
	}
	go p.run(func() bool {
		r, _, _ := procDwmFlush.Call() // returns when Windows has put the next picture together
		return r == 0
	}, func() { fyne.DoAndWait(draw) })
	return p
}
