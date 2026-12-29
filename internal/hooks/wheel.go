package hooks

import (
	"fmt"
	"time"
)

// wheelStep is one notch of an ordinary wheel, in the units of Windows and Linux.
// Touchpads and very smooth wheels send smaller parts, which are left alone.
const wheelStep = 120

// wheelFilter leaves out the steps in the wrong direction that a worn wheel sends while
// scrolling. All systems share it. Nil lets everything pass.
type wheelFilter struct {
	delay time.Duration
	log   func(string)
	seen  bool          // up and at are set
	up    bool          // the direction of the last step that passed
	at    time.Duration // and its time
}

// newWheelFilter returns nil, which filters nothing, if the delay is 0.
func newWheelFilter(delay time.Duration, log func(string)) *wheelFilter {
	if delay <= 0 {
		return nil
	}
	return &wheelFilter{delay: delay, log: log}
}

// pass reports whether a step may pass. Times are from any fixed starting point.
func (w *wheelFilter) pass(up bool, at time.Duration) bool {
	if w == nil {
		return true
	}
	// Counted from the last step that passed, so someone who really turns the wheel the
	// other way is never held up for longer than the delay.
	if gap := at - w.at; w.seen && up != w.up && gap < w.delay {
		w.log(fmt.Sprintf("🛑 STRICT BLOCK: Scroll in the wrong direction (%.0fms after the last, delay: %.0fms)", ms(gap), ms(w.delay)))
		return false
	}
	w.seen, w.up, w.at = true, up, at
	return true
}
