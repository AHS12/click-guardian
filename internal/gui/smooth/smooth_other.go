//go:build !windows

package smooth

import (
	"time"

	"fyne.io/fyne/v2"
	"github.com/go-gl/glfw/v3.4/glfw"
)

// Start makes a pacer for a window, off until SetActive or For. Call it once the app is running.
//
// Frames come at the speed of the screen. On X11 and macOS, drawing may itself wait for the
// screen, which then keeps the two in step.
func Start(fyne.Window) *Pacer {
	p := &Pacer{wake: make(chan struct{}, 1)}
	draw := findLoop()
	if draw == nil {
		return p
	}
	var (
		rate    int // frames a second, or 0 if Fyne's own are enough
		checked time.Time
		next    time.Time
	)
	go p.run(func() bool {
		if time.Since(checked) > 5*time.Second { // the screen may have changed
			checked = time.Now()
			fyne.DoAndWait(func() { rate = frameRate(screenRate(), glfw.GetPlatform() == glfw.PlatformWayland) })
		}
		if rate == 0 {
			time.Sleep(200 * time.Millisecond)
			return true
		}
		var wait time.Duration
		next, wait = pace(next, time.Now(), time.Second/time.Duration(rate))
		time.Sleep(wait)
		return true
	}, func() {
		if rate != 0 {
			fyne.DoAndWait(draw)
		}
	})
	return p
}

// screenRate returns how often the fastest screen refreshes in a second. Wayland doesn't
// tell which screen a window is on.
var screenRate = func() int {
	rate := 0
	for _, m := range glfw.GetMonitors() {
		if mode := m.GetVideoMode(); mode != nil {
			rate = max(rate, mode.RefreshRate)
		}
	}
	return rate
}
