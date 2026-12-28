package hooks

import (
	"fmt"
	"sync"
	"time"
)

// filter decides which clicks to block, for the Linux and macOS hooks. The Windows hook
// has its own, older rules. Times are the events' own, from any fixed starting point.
type filter struct {
	delay     time.Duration
	protected map[string]bool
	dragFix   bool
	threshold time.Duration
	log       func(string)

	mu      sync.Mutex
	blocked int
	buttons map[string]*buttonState
}

type buttonState struct {
	seen        bool          // lastDown and lastUp are set
	lastDown    time.Duration // the last press, blocked or not
	lastUp      time.Duration // the last release that ended an allowed click
	downBlocked bool          // so the release that follows is blocked too
	held        *heldRelease  // a release drag fix is holding back
}

type heldRelease struct{ at time.Duration }

// clickNames are what the log calls the buttons.
var clickNames = map[string]string{
	"left": "Left", "right": "Right", "middle": "Middle", "xbutton1": "XBUTTON1", "xbutton2": "XBUTTON2",
}

// press reports whether a press may pass.
func (f *filter) press(button string, at time.Duration) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.protected[button] {
		return true
	}
	b := f.button(button)
	if b.held != nil { // the button bounced in the middle of a drag: it never really let go
		b.held = nil
		b.lastDown = at
		f.blocked++
		f.log(fmt.Sprintf("🛡️ DRAG FIX: Blocked bounce for %s button (UP+DOWN suppressed)", clickNames[button]))
		return false
	}
	gap := min(at-b.lastDown, at-b.lastUp)
	tooSoon := b.seen && gap < f.delay
	b.seen, b.lastDown, b.downBlocked = true, at, tooSoon
	if tooSoon {
		f.blocked++
		f.log(fmt.Sprintf("🛑 STRICT BLOCK: %s hardware bounce/double-click (%.0fms after previous, delay: %.0fms) - Total blocked: %d",
			clickNames[button], ms(gap), ms(f.delay), f.blocked))
		return false
	}
	f.log(fmt.Sprintf("✅ ALLOWED: %s button press", clickNames[button]))
	return true
}

// release reports whether a release may pass. When drag fix holds it back, send is
// called later, unless the button turns out to have bounced.
func (f *filter) release(button string, at time.Duration, send func()) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.protected[button] {
		return true
	}
	b := f.button(button)
	if b.downBlocked { // the system never saw this press
		b.downBlocked = false
		return false
	}
	if f.dragFix {
		held := &heldRelease{at: at}
		b.held = held
		time.AfterFunc(f.threshold, func() {
			f.mu.Lock()
			real := b.held == held
			if real {
				f.finishClick(button, b, at)
				b.held = nil
			}
			f.mu.Unlock()
			if real {
				send()
			}
		})
		return false
	}
	f.finishClick(button, b, at)
	return true
}

func (f *filter) finishClick(button string, b *buttonState, at time.Duration) {
	f.log(fmt.Sprintf("✅ ALLOWED: %s button release (%.0fms)", clickNames[button], ms(at-b.lastDown)))
	b.lastUp = at
}

func (f *filter) button(id string) *buttonState {
	if f.buttons == nil {
		f.buttons = map[string]*buttonState{}
	}
	b := f.buttons[id]
	if b == nil {
		b = &buttonState{}
		f.buttons[id] = b
	}
	return b
}

func (f *filter) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.blocked
}

func ms(d time.Duration) float64 { return float64(d) / float64(time.Millisecond) }
