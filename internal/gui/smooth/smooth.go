// Package smooth has the window drawn as often as the screen can show it. Fyne draws 60
// times a second, out of step with the screen, so movement stutters on a screen that isn't
// 60 Hz.
package smooth

import (
	"sync/atomic"
	"time"
)

// Pacer runs a frame of the window each time the screen refreshes.
type Pacer struct {
	on    atomic.Bool
	until atomic.Int64 // when the frames for an animation end, in Unix milliseconds
	wake  chan struct{}
}

// SetActive turns the extra frames on or off. They cost some CPU time even when nothing
// changes, so they should only be on while the window is being used.
func (p *Pacer) SetActive(on bool) {
	if p.on.Swap(on) != on && on {
		p.wakeUp()
	}
}

// For turns the extra frames on for the length of an animation.
func (p *Pacer) For(d time.Duration) {
	if end := time.Now().Add(d).UnixMilli(); end > p.until.Load() {
		p.until.Store(end)
		p.wakeUp()
	}
}

func (p *Pacer) wakeUp() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// run calls frame after each wait. frame has to return only when it is done.
func (p *Pacer) run(wait func() bool, frame func()) {
	for {
		if !p.on.Load() && time.Now().UnixMilli() >= p.until.Load() {
			<-p.wake
			continue
		}
		start := time.Now()
		if !wait() || time.Since(start) < 500*time.Microsecond {
			// The screen is off, or was refreshed just now
			time.Sleep(4 * time.Millisecond)
		}
		frame()
	}
}

// frameRate returns how many frames a second to try for on a screen, or 0 if the 60 that
// Fyne draws are enough.
func frameRate(screen int, wayland bool) int {
	screen = min(screen, 240)
	if wayland {
		// Fyne draws only once the desktop has asked for the next frame, and looks for that
		// 60 times a second. Looking twice for each frame doesn't miss one.
		return 2 * max(screen, 60)
	}
	if screen <= 62 {
		return 0
	}
	return screen
}

// pace returns when the next frame is due and how long to wait for it. A late frame isn't
// made up for, and there is always some time left between frames for everything else.
func pace(last, now time.Time, frame time.Duration) (next time.Time, wait time.Duration) {
	next = last.Add(frame)
	if wait = next.Sub(now); wait < frame/4 {
		wait = frame / 4
		next = now.Add(wait)
	}
	return next, wait
}
