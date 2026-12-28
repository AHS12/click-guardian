package components

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestCounterTextAlwaysFits(t *testing.T) {
	test.NewTempApp(t)
	for digits := 1; digits <= 12; digits++ {
		s := strings.Repeat("8", digits)
		w := fyne.MeasureText(s, fitText(s), fyne.TextStyle{Bold: true}).Width
		if w > counterWidth+1 {
			t.Errorf("%d digits are %.1f wide, more than %d", digits, w, counterWidth)
		}
	}
}

func TestToggleReportsEachChangeOnce(t *testing.T) {
	test.NewTempApp(t)
	var got []bool
	s := NewToggle("x", false, func(on bool) { got = append(got, on) })
	test.Tap(s)
	s.SetOn(true)
	test.Tap(s)
	s.Disable()
	test.Tap(s)
	if len(got) != 2 || !got[0] || got[1] {
		t.Errorf("got %v", got)
	}
}

func TestRingSettlesInEveryState(t *testing.T) {
	test.NewTempApp(t)
	r := NewStatusRing()
	run := func(d time.Duration) {
		for ; d > 0; d -= 16 * time.Millisecond {
			r.advance(16 * time.Millisecond)
		}
	}
	check := func(name string, progress, failed float32) {
		t.Helper()
		if r.moving() || r.progress != progress || r.failed != failed || r.text != 1 || r.shield != 0 {
			t.Errorf("%s: moving %v progress %v failed %v text %v shield %v",
				name, r.moving(), r.progress, r.failed, r.text, r.shield)
		}
	}
	r.SetState(RingActive)
	run(4 * time.Second)
	check("started", 1, 0)

	r.SetState(RingStopped)
	run(4 * time.Second)
	check("stopped", 0, 0)

	r.SetState(RingActive) // interrupted while the shield is showing
	run(400 * time.Millisecond)
	r.SetState(RingFailed)
	run(4 * time.Second)
	check("failed", 0, 1)

	r.SetVisible(false) // hidden windows skip the animation
	r.SetState(RingActive)
	check("hidden", 1, 0)
}
