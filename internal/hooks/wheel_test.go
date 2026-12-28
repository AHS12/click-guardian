package hooks

import (
	"testing"
	"time"
)

func TestWheelFilter(t *testing.T) {
	const down, up = false, true
	blocked := 0
	w := newWheelFilter(100*time.Millisecond, func(string) { blocked++ })
	for i, s := range []struct {
		up   bool
		at   int // milliseconds
		pass bool
	}{
		{down, 1000, true}, {down, 1010, true}, // fast scrolling
		{up, 1020, false}, {down, 1030, true}, // a stray step
		{up, 1040, false}, {up, 1080, false}, {up, 1129, false}, {up, 1130, true}, // a real change of direction
		{up, 1140, true}, {down, 1150, false},
		{down, 2000, true}, // after a pause
	} {
		if got := w.pass(s.up, time.Duration(s.at)*time.Millisecond); got != s.pass {
			t.Errorf("step %d: passed = %v, want %v", i, got, s.pass)
		}
	}
	if blocked != 5 {
		t.Errorf("logged %d, want 5", blocked)
	}
}

func TestWheelFilterFirstStep(t *testing.T) {
	w := newWheelFilter(100*time.Millisecond, func(string) {})
	if !w.pass(true, 0) || w.pass(false, 1) { // a coarse clock may start with 0
		t.Error("forgot the first step")
	}
}

func TestWheelFilterOff(t *testing.T) {
	w := newWheelFilter(0, nil)
	if !w.pass(true, 1) || !w.pass(false, 2) {
		t.Error("blocked a step while off")
	}
}
