package hooks

import (
	"bytes"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestReadMouse(t *testing.T) {
	device := func(files map[string]string) string {
		dir := t.TempDir()
		for name, content := range files {
			path := filepath.Join(dir, name)
			os.MkdirAll(filepath.Dir(path), 0o755)
			os.WriteFile(path, []byte(content+"\n"), 0o644)
		}
		return dir
	}
	mouse := map[string]string{"name": "USB Mouse", "id/vendor": "046d", "capabilities/key": "1f0000 0 0 0 0",
		"capabilities/rel": "1943", "capabilities/abs": "0", "capabilities/msc": "10"}
	info, ok := readMouse(device(mouse))
	if !ok || info.vendor != 0x046d || len(info.keys) != 5 || info.keys[0] != btnLeft || info.mscs[0] != 4 {
		t.Errorf("mouse: ok = %v, %+v", ok, info)
	}
	mouse["name"] = copyPrefix + "USB Mouse"
	if _, ok := readMouse(device(mouse)); ok {
		t.Error("would take over its own copy")
	}
	if _, ok := readMouse(device(map[string]string{"name": "Touchpad", "capabilities/key": "1f0000 0 0 0 0", "capabilities/abs": "3"})); ok {
		t.Error("took a touchpad for a mouse")
	}
}

func TestWheelPasses(t *testing.T) {
	w := newWheelFilter(100*time.Millisecond, func(string) {})
	frame := func(at int64, steps, parts int32) []inputEvent {
		return []inputEvent{{Time: unix.NsecToTimeval(at * 1e6), Type: evRel, Code: relWheel, Value: steps},
			{Time: unix.NsecToTimeval(at * 1e6), Type: evRel, Code: relWheel2, Value: parts}, {Type: evSyn}}
	}
	for i, s := range []struct {
		frame []inputEvent
		want  bool
	}{
		{frame(1000, -1, -120), true}, {frame(1010, 1, 120), false},
		{frame(1020, 1, 15), true}, // a very smooth wheel
		{[]inputEvent{{Type: evRel, Code: relX, Value: 1}, {Type: evSyn}}, true},
		{frame(1200, 1, 120), true},
	} {
		if got := wheelPasses(w, s.frame); got != s.want {
			t.Errorf("frame %d: passed = %v, want %v", i, got, s.want)
		}
	}
}

// TestVirtualMouse runs the whole hook: a virtual mouse clicks, and the test reads what
// comes out of the copy. It needs root, and takes over the computer's own mice meanwhile.
func TestVirtualMouse(t *testing.T) {
	if os.Getenv("CLICK_GUARDIAN_UINPUT") == "" {
		t.Skip("set CLICK_GUARDIAN_UINPUT=1 to run this")
	}
	info := mouseInfo{bus: 3, vendor: 0x1234, product: 0x5678, model: 1,
		keys: []int{0x110, 0x111, 0x112, 0x113, 0x114}, rels: []int{relX, relY, relWheel, relWheel2}}
	mouse, err := makeMouse("Test Mouse", info)
	if err != nil {
		t.Fatal(err)
	}
	defer mouse.Close()
	time.Sleep(500 * time.Millisecond)

	log := make(chan string, 1000)
	h := newPlatformHook()
	h.SetProtectedButtons([]string{"left"})
	h.SetScrollDelay(100)
	if err := h.Start(50*time.Millisecond, log); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Second) // for the copy to appear and the mouse to be taken over

	var output *os.File
	paths, _ := filepath.Glob("/sys/class/input/event*")
	for _, p := range paths {
		if name, _ := os.ReadFile(p + "/device/name"); string(bytes.TrimSpace(name)) == copyPrefix+"Test Mouse" {
			if output, err = os.Open("/dev/input/" + filepath.Base(p)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if output == nil {
		t.Fatal("there is no copy of the mouse")
	}
	defer output.Close()
	events := make(chan inputEvent, 100)
	go func() {
		for {
			var e inputEvent
			if binary.Read(output, binary.NativeEndian, &e) != nil {
				return
			}
			events <- e
		}
	}()

	send := func(kind, code uint16, value int32) {
		binary.Write(mouse, binary.NativeEndian, []inputEvent{{Type: kind, Code: code, Value: value}, {Type: evSyn}})
	}
	click := func(code uint16, pause time.Duration) {
		send(evKey, code, 1)
		time.Sleep(5 * time.Millisecond)
		send(evKey, code, 0)
		time.Sleep(pause)
	}
	click(0x110, 10*time.Millisecond)
	click(0x110, 200*time.Millisecond) // the bounce
	click(0x110, 200*time.Millisecond)
	click(0x111, 10*time.Millisecond) // the right button isn't protected
	click(0x111, 200*time.Millisecond)
	scroll := func(steps int32) {
		binary.Write(mouse, binary.NativeEndian, []inputEvent{{Type: evRel, Code: relWheel, Value: steps},
			{Type: evRel, Code: relWheel2, Value: steps * wheelStep}, {Type: evSyn}})
		time.Sleep(10 * time.Millisecond)
	}
	scroll(-1)
	scroll(1) // the stray step
	scroll(-1)
	time.Sleep(200 * time.Millisecond)
	scroll(3)
	send(evRel, relX, 7)
	time.Sleep(200 * time.Millisecond)

	left, right, moved := 0, 0, int32(0)
	var steps, parts []int32
	for len(events) > 0 {
		switch e := <-events; {
		case e.Type == evKey && e.Code == 0x110:
			left++
		case e.Type == evKey && e.Code == 0x111:
			right++
		case e.Type == evRel && e.Code == relX:
			moved += e.Value
		case e.Type == evRel && e.Code == relWheel:
			steps = append(steps, e.Value)
		case e.Type == evRel && e.Code == relWheel2:
			parts = append(parts, e.Value)
		}
	}
	if left != 4 || right != 4 || moved != 7 || h.GetBlockedCount() != 1 {
		t.Errorf("got %d left and %d right events, moved %d, blocked %d; want 4, 4, 7, 1", left, right, moved, h.GetBlockedCount())
	}
	if !slices.Equal(steps, []int32{-1, -1, 3}) || !slices.Equal(parts, []int32{-120, -120, 360}) {
		t.Errorf("scrolled %v and %v, want [-1 -1 3] and [-120 -120 360]", steps, parts)
	}
	if err := h.Stop(); err != nil {
		t.Error(err)
	}
	if !h.Alive(time.Second) {
		t.Error("not alive after stopping")
	}
}

// TestUdevRule checks that the installed udev rule marks a mouse and /dev/uinput for the
// person at the computer. The system gives access to what has the mark.
func TestUdevRule(t *testing.T) {
	if os.Getenv("CLICK_GUARDIAN_UDEV") == "" {
		t.Skip("set CLICK_GUARDIAN_UDEV=1 to run this, with the rule installed")
	}
	mouse, err := makeMouse("Rule Test Mouse", mouseInfo{bus: 3, vendor: 0x1234, product: 0x5678, model: 1,
		keys: []int{0x110, 0x111, 0x112}, rels: []int{relX, relY, relWheel}})
	if err != nil {
		t.Fatal(err)
	}
	defer mouse.Close()
	time.Sleep(500 * time.Millisecond)
	exec.Command("udevadm", "settle").Run()

	devices := []string{"/dev/uinput"}
	paths, _ := filepath.Glob("/sys/class/input/event*")
	for _, p := range paths {
		if name, _ := os.ReadFile(p + "/device/name"); string(bytes.TrimSpace(name)) == "Rule Test Mouse" {
			devices = append(devices, "/dev/input/"+filepath.Base(p))
		}
	}
	if len(devices) != 2 {
		t.Fatal("the virtual mouse didn't appear")
	}
	for _, d := range devices {
		out, err := exec.Command("udevadm", "info", "--query=property", "--name="+d).CombinedOutput()
		if err != nil || !bytes.Contains(out, []byte(":uaccess:")) {
			t.Errorf("%s isn't marked for access: %v\n%s", d, err, out)
		}
	}
}
