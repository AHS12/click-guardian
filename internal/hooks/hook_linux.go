package hooks

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"math/bits"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

// The Linux hook takes each mouse for itself (evdev's grab) and passes its events on
// through a copy of it (uinput), leaving out the clicks to block. This works the same on
// Wayland and X11. If the program ends for any reason, the system gives the mouse back.
//
// It needs access to the mouse and to /dev/uinput, which the udev rule in
// internal/background/70-click-guardian.rules gives the person sitting at the computer.

const (
	evSyn, evKey, evRel, evMsc = 0x00, 0x01, 0x02, 0x04

	relX, relY, absX    = 0x00, 0x01, 0x00
	relWheel, relWheel2 = 0x08, 0x0b // in steps, and in parts of a step on newer systems
	btnLeft             = 0x110

	eviocgrab = 0x40044590
	eviocgkey = 0x80604518 // the buttons held down, 96 bytes

	uiDevCreate = 0x5501
	uiDevSetup  = 0x405c5503
	uiSetEvBit  = 0x40045564
	uiSetKeyBit = 0x40045565
	uiSetRelBit = 0x40045566
	uiSetMscBit = 0x40045568

	copyPrefix   = "Click Guardian: "
	rescanPeriod = 3 * time.Second
)

var linuxButtons = map[uint16]string{
	0x110: "left", 0x111: "right", 0x112: "middle",
	0x113: "xbutton1", 0x114: "xbutton2", // side and extra
	0x115: "xbutton2", 0x116: "xbutton1", // forward and back
}

type inputEvent struct {
	Time       unix.Timeval
	Type, Code uint16
	Value      int32
}

type linuxHook struct {
	filtered
	stop  chan struct{}
	ended sync.WaitGroup

	mu   sync.Mutex
	mice map[string]*linuxMouse // by path, such as /dev/input/event5
}

type linuxMouse struct {
	path  string
	info  mouseInfo
	in    *os.File
	fd    int
	wheel *wheelFilter

	writing sync.Mutex
	out     *os.File
}

func newPlatformHook() MouseHook { return &linuxHook{} }

func (h *linuxHook) IsSupported() bool { return true }

func (h *linuxHook) Start(delay time.Duration, logChan chan string) error {
	if h.running {
		return errors.New("hook is already running")
	}
	h.newFilter(delay, logChan)
	h.stop = make(chan struct{})
	h.mice = map[string]*linuxMouse{}
	if err := h.scan(); err != nil {
		return err
	}
	h.running = true
	h.mu.Lock()
	found := len(h.mice) > 0
	h.mu.Unlock()
	if found {
		h.f.log("🎯 Protection active")
	} else {
		h.f.log("⚠️ No mouse was found. Touchpads and tablets aren't filtered. Protection begins when you connect a mouse")
	}

	h.ended.Add(1)
	go func() { // mice plugged in later
		defer h.ended.Done()
		tick := time.NewTicker(rescanPeriod)
		defer tick.Stop()
		for {
			select {
			case <-h.stop:
				return
			case <-tick.C:
				h.scan()
			}
		}
	}()
	return nil
}

func (h *linuxHook) Stop() error {
	if !h.running {
		return nil
	}
	h.running = false
	close(h.stop)
	h.mu.Lock()
	for _, m := range h.mice {
		m.in.Close()
	}
	h.mu.Unlock()
	h.ended.Wait()
	h.f.log("🛑 Protection stopped")
	return nil
}

// scan takes over every mouse it doesn't have yet. It fails only if there are mice and
// none could be opened.
func (h *linuxHook) scan() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	select {
	case <-h.stop:
		return nil
	default:
	}

	paths, _ := filepath.Glob("/dev/input/event*")
	var failed error
	for _, path := range paths {
		if h.mice[path] != nil {
			continue
		}
		info, ok := readMouse(filepath.Join("/sys/class/input", filepath.Base(path), "device"))
		if !ok {
			continue
		}
		m, err := openMouse(path, info)
		if err != nil {
			failed = err
			continue
		}
		m.wheel = newWheelFilter(h.scroll, h.f.log)
		h.mice[path] = m
		h.ended.Add(1)
		go h.run(m)
	}
	if len(h.mice) == 0 && failed != nil {
		if errors.Is(failed, fs.ErrPermission) || errors.Is(failed, fs.ErrNotExist) {
			return fmt.Errorf("%w (%v)", ErrPermission, failed)
		}
		return failed
	}
	return nil
}

// run passes one mouse's events on until it is unplugged or the hook stops.
func (h *linuxHook) run(m *linuxMouse) {
	defer h.ended.Done()
	defer func() {
		m.in.Close()
		m.writing.Lock()
		m.out.Close() // the system lets go of any button still held on the copy
		m.writing.Unlock()
		h.mu.Lock()
		delete(h.mice, m.path)
		h.mu.Unlock()
	}()

	// Give the desktop time to notice the copy, and never take the mouse in the middle of
	// a click: its release would go to the copy, which was never pressed.
	time.Sleep(300 * time.Millisecond)
	for m.anyButtonHeld() {
		select {
		case <-h.stop:
			return
		case <-time.After(20 * time.Millisecond):
		}
	}
	if err := unix.IoctlSetInt(m.fd, eviocgrab, 1); err != nil {
		h.f.log(fmt.Sprintf("⚠️ Could not take over %s: %v", m.info.name, err))
		// Wait for it to be free, but keep the entry so scan doesn't make copy after copy
		<-h.stop
		return
	}
	h.f.log("🖱️ Protecting " + m.info.name)

	const size = 24
	buf := make([]byte, 64*size)
	out := make([]byte, 0, len(buf))
	frame := make([]inputEvent, 0, 64)
	for {
		n, err := m.in.Read(buf)
		if err != nil {
			return
		}
		out = out[:0]
		events := buf[:n-n%size]
		frame = frame[:0]
		for i := 0; i < len(events); i += size {
			var e inputEvent
			binary.Decode(events[i:i+size], binary.NativeEndian, &e)
			frame = append(frame, e)
			if e.Type != evSyn && i+size < len(events) {
				continue
			}
			// These events happened together
			scroll := wheelPasses(m.wheel, frame)
			first := i + size - len(frame)*size
			for j, e := range frame {
				isWheel := e.Type == evRel && (e.Code == relWheel || e.Code == relWheel2)
				if isWheel && !scroll || !h.passes(m, e) {
					continue
				}
				out = append(out, events[first+j*size:first+(j+1)*size]...)
			}
			frame = frame[:0]
		}
		m.write(out)
	}
}

// wheelPasses reports whether the scroll in a frame may pass, if it has one. Newer systems
// report each step twice, in both units, and both have to share one fate.
func wheelPasses(w *wheelFilter, frame []inputEvent) bool {
	turned := int32(0)
	var at time.Duration
	for _, e := range frame {
		if e.Type != evRel || e.Value == 0 {
			continue
		}
		if e.Code == relWheel2 && e.Value%wheelStep != 0 {
			return true
		}
		if e.Code == relWheel || e.Code == relWheel2 {
			turned, at = e.Value, time.Duration(e.Time.Nano())
		}
	}
	return turned == 0 || w.pass(turned > 0, at)
}

func (h *linuxHook) passes(m *linuxMouse, e inputEvent) bool {
	switch e.Type {
	case evSyn, evRel, evMsc:
		return true
	case evKey:
		button, known := linuxButtons[e.Code]
		if !known {
			return true
		}
		at := time.Duration(e.Time.Nano())
		if e.Value != 0 {
			return h.f.press(button, at)
		}
		return h.f.release(button, at, func() {
			var b bytes.Buffer
			binary.Write(&b, binary.NativeEndian, []inputEvent{{Type: evKey, Code: e.Code}, {Type: evSyn}})
			m.write(b.Bytes())
		})
	}
	return false // the copy doesn't have the rest
}

func (m *linuxMouse) write(events []byte) {
	if len(events) == 0 {
		return
	}
	m.writing.Lock()
	defer m.writing.Unlock()
	m.out.Write(events)
}

func (m *linuxMouse) anyButtonHeld() bool {
	var keys [96]byte
	if ioctl(m.fd, eviocgkey, keys[:]) != nil {
		return false
	}
	for code := range linuxButtons {
		if keys[code/8]&(1<<(code%8)) != 0 {
			return true
		}
	}
	return false
}

// mouseInfo describes a mouse, as the system lists it.
type mouseInfo struct {
	name                        string
	bus, vendor, product, model uint16
	keys, rels, mscs            []int
}

// readMouse reads a device's description from /sys, which needs no permission. It
// reports false for anything but a mouse: touchpads and tablets give positions, not
// movements, and our own copies are left alone.
func readMouse(dir string) (info mouseInfo, ok bool) {
	read := func(name string) string {
		b, _ := os.ReadFile(filepath.Join(dir, name))
		return strings.TrimSpace(string(b))
	}
	info.name = read("name")
	info.keys = parseBits(read("capabilities/key"))
	info.rels = parseBits(read("capabilities/rel"))
	info.mscs = parseBits(read("capabilities/msc"))
	id := func(name string) uint16 {
		v, _ := strconv.ParseUint(read("id/"+name), 16, 16)
		return uint16(v)
	}
	info.bus, info.vendor, info.product, info.model = id("bustype"), id("vendor"), id("product"), id("version")

	has := func(set []int, code int) bool {
		for _, c := range set {
			if c == code {
				return true
			}
		}
		return false
	}
	return info, !strings.HasPrefix(info.name, copyPrefix) &&
		has(info.keys, btnLeft) && has(info.rels, relX) && has(info.rels, relY) &&
		!has(parseBits(read("capabilities/abs")), absX)
}

// parseBits reads a /sys bitmap: words in hexadecimal, the highest first.
func parseBits(s string) (set []int) {
	words := strings.Fields(s)
	for i := range words {
		w, _ := strconv.ParseUint(words[len(words)-1-i], 16, bits.UintSize)
		for ; w != 0; w &= w - 1 {
			set = append(set, i*bits.UintSize+bits.TrailingZeros64(w))
		}
	}
	return set
}

// openMouse opens a mouse and makes its copy. It isn't grabbed yet.
func openMouse(path string, info mouseInfo) (*linuxMouse, error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: path, Err: err}
	}
	in := os.NewFile(uintptr(fd), path)
	out, err := makeMouse(copyPrefix+info.name, info)
	if err != nil {
		in.Close()
		return nil, err
	}
	return &linuxMouse{path: path, info: info, in: in, fd: fd, out: out}, nil
}

// makeMouse makes a virtual mouse.
func makeMouse(name string, info mouseInfo) (*os.File, error) {
	const uinput = "/dev/uinput"
	fd, err := unix.Open(uinput, unix.O_WRONLY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: uinput, Err: err}
	}
	set := func(request uint, values ...int) {
		for _, v := range values {
			if err == nil {
				err = unix.IoctlSetInt(fd, request, v)
			}
		}
	}
	set(uiSetEvBit, evKey, evRel)
	set(uiSetKeyBit, info.keys...)
	set(uiSetRelBit, info.rels...)
	if len(info.mscs) > 0 {
		set(uiSetEvBit, evMsc)
		set(uiSetMscBit, info.mscs...)
	}

	// The same maker and model, so the desktop treats the copy as it does the mouse
	var setup struct {
		Bus, Vendor, Product, Version uint16
		Name                          [80]byte
		Effects                       uint32
	}
	setup.Bus, setup.Vendor, setup.Product, setup.Version = info.bus, info.vendor, info.product, info.model
	copy(setup.Name[:79], name)
	var b bytes.Buffer
	binary.Write(&b, binary.NativeEndian, setup)
	if err == nil {
		err = ioctl(fd, uiDevSetup, b.Bytes())
	}
	set(uiDevCreate, 0)
	if err != nil {
		unix.Close(fd)
		return nil, fmt.Errorf("could not make the virtual mouse %s: %w", name, err)
	}
	return os.NewFile(uintptr(fd), uinput), nil
}
