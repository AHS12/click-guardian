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
	on, ended atomic.Bool
	until     atomic.Int64 // when the frames for an animation end, in Unix milliseconds
	wake      chan struct{}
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

// End stops the pacer for good. Call it on the main thread before the app quits.
func (p *Pacer) End() { p.ended.Store(true) }

// run calls frame after each wait. frame has to return only when it is done.
func (p *Pacer) run(wait func() bool, frame func()) {
	for !p.ended.Load() {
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
