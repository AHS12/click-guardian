package hooks

import (
	"testing"
	"time"
)

const msec = time.Millisecond

func newTestFilter(dragFix bool) *filter {
	return &filter{delay: 50 * msec, protected: map[string]bool{"left": true}, dragFix: dragFix,
		threshold: 20 * msec, log: func(string) {}}
}

func TestFilterBlocksBounce(t *testing.T) {
	f := newTestFilter(false)
	steps := []struct {
		down bool
		at   time.Duration
		pass bool
	}{
		{true, 1000 * msec, true}, {false, 1080 * msec, true},
		{true, 1090 * msec, false}, {false, 1100 * msec, false}, // bounce: neither half gets through
		{true, 1300 * msec, true}, {false, 1301 * msec, true}, // a very short click is still a click
	}
	for i, s := range steps {
		got := false
		if s.down {
			got = f.press("left", s.at)
		} else {
			got = f.release("left", s.at, nil)
		}
		if got != s.pass {
			t.Errorf("step %d: passed = %v, want %v", i, got, s.pass)
		}
	}
	if f.count() != 1 {
		t.Errorf("blocked %d, want 1", f.count())
	}
}

func TestFilterLeavesTheRestAlone(t *testing.T) {
	f := newTestFilter(false)
	if !f.release("left", msec, nil) {
		t.Error("swallowed the release of a press made before protection started")
	}
	if !f.press("left", 2*msec) {
		t.Error("blocked the first press")
	}
	for i := range 4 {
		if !f.press("right", time.Duration(i)*msec) {
			t.Error("blocked an unprotected button")
		}
	}
}

func TestDragFix(t *testing.T) {
	f := newTestFilter(true)
	sent := make(chan struct{}, 2)
	send := func() { sent <- struct{}{} }
	f.press("left", 1000*msec)
	if f.release("left", 2000*msec, send) || f.press("left", 2005*msec) {
		t.Error("a bounce during a drag got through")
	}
	select {
	case <-sent:
		t.Fatal("the bounce ended the drag")
	case <-time.After(60 * msec):
	}
	f.release("left", 3000*msec, send)
	select {
	case <-sent:
	case <-time.After(time.Second):
		t.Fatal("the real release was never sent")
	}
}
