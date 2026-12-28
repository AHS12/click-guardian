package hooks

import (
	"os"
	"strings"
	"testing"
	"time"
	"unsafe"
)

const testDelay = 60 * time.Millisecond

// useTestHook sets up the filter without installing it, so no real click is touched.
func useTestHook(t *testing.T) *WindowsHook {
	w := newPlatformHook().(*WindowsHook)
	w.SetProtectedButtons([]string{"left", "right", "xbutton1", "xbutton2"})
	w.reset(testDelay, make(chan string, 1000))
	globalHook = w
	t.Cleanup(func() { globalHook = nil })
	return w
}

// passes sends an event through the filter and reports whether it was let through.
func passes(message uintptr, info MSLLHOOKSTRUCT) bool {
	return LowLevelMouseProc(0, message, unsafe.Pointer(&info)) == 0
}

func expect(t *testing.T, what string, got, want bool) {
	t.Helper()
	if got != want {
		t.Errorf("%s: passed = %v, want %v", what, got, want)
	}
}

func TestWindowsBlocksBounce(t *testing.T) {
	w := useTestHook(t)
	none := MSLLHOOKSTRUCT{}
	expect(t, "press", passes(WM_LBUTTONDOWN, none), true)
	time.Sleep(2 * testDelay)
	expect(t, "release", passes(WM_LBUTTONUP, none), true)
	expect(t, "bounced press", passes(WM_LBUTTONDOWN, none), false)
	expect(t, "bounced release", passes(WM_LBUTTONUP, none), false)
	time.Sleep(2 * testDelay)
	expect(t, "next press", passes(WM_LBUTTONDOWN, none), true)
	expect(t, "next release", passes(WM_LBUTTONUP, none), true)
	if w.GetBlockedCount() != 1 {
		t.Errorf("blocked %d, want 1", w.GetBlockedCount())
	}
}

// Windows hides a press from the filter while an administrator's window is in front, but
// the release comes through once the click has brought another window forward (issue 26).
func TestWindowsReleaseWithoutSeenPress(t *testing.T) {
	useTestHook(t)
	none := MSLLHOOKSTRUCT{}
	expect(t, "first release", passes(WM_LBUTTONUP, none), true)
	expect(t, "release soon after another", passes(WM_LBUTTONUP, none), true)
	expect(t, "press right after a click", passes(WM_LBUTTONDOWN, none), false)
	expect(t, "its release", passes(WM_LBUTTONUP, none), false)
	expect(t, "release after that", passes(WM_LBUTTONUP, none), true)
}

// If the release of a blocked press was hidden too, a later release isn't its release.
func TestWindowsForgetsBlockedPress(t *testing.T) {
	w := useTestHook(t)
	none := MSLLHOOKSTRUCT{}
	passes(WM_LBUTTONDOWN, none)
	passes(WM_LBUTTONUP, none)
	expect(t, "bounced press", passes(WM_LBUTTONDOWN, none), false)
	w.lastDownTime[WM_LBUTTONDOWN] = time.Now().Add(-2 * time.Second)
	expect(t, "much later release", passes(WM_LBUTTONUP, none), true)
}

func TestWindowsSideButtonsApart(t *testing.T) {
	useTestHook(t)
	x1, x2 := MSLLHOOKSTRUCT{MouseData: 1 << 16}, MSLLHOOKSTRUCT{MouseData: 2 << 16}
	expect(t, "press 1", passes(WM_XBUTTONDOWN, x1), true)
	time.Sleep(2 * testDelay)
	expect(t, "press 2", passes(WM_XBUTTONDOWN, x2), true)
	expect(t, "release 1", passes(WM_XBUTTONUP, x1), true)
	expect(t, "release 2", passes(WM_XBUTTONUP, x2), true)
}

// The release that drag fix sends later must arrive, whatever was blocked meanwhile.
func TestWindowsDragFixRelease(t *testing.T) {
	w := useTestHook(t)
	none := MSLLHOOKSTRUCT{}
	w.lastDownTime[WM_LBUTTONDOWN] = time.Now()
	expect(t, "bounced press", passes(WM_LBUTTONDOWN, none), false)
	expect(t, "drag fix's release", passes(WM_LBUTTONUP, MSLLHOOKSTRUCT{Flags: 1, DwExtraInfo: ownEvent}), true)
	expect(t, "bounced release", passes(WM_LBUTTONUP, none), false)
}

// TestWindowsRealMouse presses a button before the hook starts, so the hook sees only the
// release, and then asks Windows whether the button is still down. It clicks for real.
func TestWindowsRealMouse(t *testing.T) {
	if os.Getenv("CLICK_GUARDIAN_REAL_MOUSE") == "" {
		t.Skip("set CLICK_GUARDIAN_REAL_MOUSE=1 to click with the real mouse")
	}
	keyState := user32.NewProc("GetAsyncKeyState")
	down := func() bool {
		time.Sleep(200 * time.Millisecond)
		state, _, _ := keyState.Call(4) // VK_MBUTTON
		return state&0x8000 != 0
	}
	procMouseEvent.Call(MOUSEEVENTF_MIDDLEDOWN, 0, 0, 0, 0)
	if !down() {
		t.Fatal("Windows did not take the press")
	}
	w := newPlatformHook().(*WindowsHook)
	w.SetProtectedButtons([]string{"middle"})
	log := make(chan string, 1000)
	if err := w.Start(testDelay, log); err != nil {
		t.Fatal(err)
	}
	defer w.Stop()
	procMouseEvent.Call(MOUSEEVENTF_MIDDLEUP, 0, 0, 0, 0)
	if down() {
		t.Error("the button is stuck down")
	}

	// And it still blocks: press, release, and a bounce right after
	for _, flags := range []uintptr{MOUSEEVENTF_MIDDLEDOWN, MOUSEEVENTF_MIDDLEUP, MOUSEEVENTF_MIDDLEDOWN} {
		procMouseEvent.Call(flags, 0, 0, 0, 0)
	}
	if down() {
		t.Error("the bounce got through")
	}
	procMouseEvent.Call(MOUSEEVENTF_MIDDLEUP, 0, 0, 0, 0)
	time.Sleep(100 * time.Millisecond)
	if w.GetBlockedCount() != 1 {
		t.Errorf("blocked %d, want 1", w.GetBlockedCount())
	}
	for len(log) > 0 {
		if line := <-log; !strings.Contains(line, "drag") {
			t.Log(line)
		}
	}
}
