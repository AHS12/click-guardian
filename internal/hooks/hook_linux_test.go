package hooks

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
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

// TestVirtualMouse runs the whole hook: a virtual mouse clicks, and the test reads what
// comes out of the copy. It needs root, and takes over the computer's own mice meanwhile.
func TestVirtualMouse(t *testing.T) {
	if os.Getenv("CLICK_GUARDIAN_UINPUT") == "" {
		t.Skip("set CLICK_GUARDIAN_UINPUT=1 to run this")
	}
	info := mouseInfo{bus: 3, vendor: 0x1234, product: 0x5678, model: 1,
		keys: []int{0x110, 0x111, 0x112, 0x113, 0x114}, rels: []int{relX, relY, 8}}
	mouse, err := makeMouse("Test Mouse", info)
	if err != nil {
		t.Fatal(err)
	}
	defer mouse.Close()
	time.Sleep(500 * time.Millisecond)

	log := make(chan string, 1000)
	h := newPlatformHook()
	h.SetProtectedButtons([]string{"left"})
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
	send(evRel, relX, 7)
	time.Sleep(200 * time.Millisecond)

	left, right, moved := 0, 0, int32(0)
	for len(events) > 0 {
		switch e := <-events; {
		case e.Type == evKey && e.Code == 0x110:
			left++
		case e.Type == evKey && e.Code == 0x111:
			right++
		case e.Type == evRel && e.Code == relX:
			moved += e.Value
		}
	}
	if left != 4 || right != 4 || moved != 7 || h.GetBlockedCount() != 1 {
		t.Errorf("got %d left and %d right events, moved %d, blocked %d; want 4, 4, 7, 1", left, right, moved, h.GetBlockedCount())
	}
	if err := h.Stop(); err != nil {
		t.Error(err)
	}
	if !h.Alive(time.Second) {
		t.Error("not alive after stopping")
	}
}
