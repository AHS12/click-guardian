//go:build cgo

package hooks

/*
#cgo CFLAGS: -fblocks
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation -framework ApplicationServices
#include "hook_darwin.h"
*/
import "C"

import (
	"errors"
	"runtime"
	"sync/atomic"
	"time"
)

// The macOS hook is an event tap. It needs the Accessibility permission, which the user
// gives in System Settings.

var (
	darwinButtons = map[C.int]string{0: "left", 1: "right", 2: "middle", 3: "xbutton1", 4: "xbutton2"}

	tapFilter atomic.Pointer[filter]      // for goMouseEvent, which macOS calls
	tapWheel  atomic.Pointer[wheelFilter] // for goWheelEvent
	started   = time.Now()
)

type darwinHook struct {
	filtered
	asked bool
	done  chan struct{}
}

func newPlatformHook() MouseHook { return &darwinHook{} }

func (h *darwinHook) IsSupported() bool { return true }

func (h *darwinHook) Start(delay time.Duration, logChan chan string) error {
	if h.running {
		return errors.New("hook is already running")
	}
	h.newFilter(delay, logChan)
	tapFilter.Store(h.f)
	wheel := newWheelFilter(h.scroll, h.f.log)
	tapWheel.Store(wheel)

	result := make(chan C.int)
	h.done = make(chan struct{})
	go func() {
		runtime.LockOSThread() // the tap belongs to this thread
		defer runtime.UnlockOSThread()
		defer close(h.done)
		r := C.cgTapStart(C.bool(wheel != nil))
		result <- r
		if r == C.cgTapOK {
			C.cgTapRun()
		}
	}()

	switch <-result {
	case C.cgTapOK:
	case C.cgTapNoPermission:
		if !h.asked { // the system's request, once
			h.asked = true
			C.cgAskPermission()
		}
		return ErrPermission
	default:
		return errors.New("macOS refused the event tap")
	}
	h.running = true
	h.f.log("🎯 Protection active")
	return nil
}

func (h *darwinHook) Stop() error {
	if !h.running {
		return nil
	}
	h.running = false
	C.cgTapStop()
	<-h.done
	h.f.log("🛑 Protection stopped")
	return nil
}

// goWheelEvent reports whether one step of the wheel may pass.
//
//export goWheelEvent
func goWheelEvent(up C.bool) C.bool {
	return C.bool(tapWheel.Load().pass(bool(up), time.Since(started)))
}

// goMouseEvent reports whether a click may pass. The time is when the event got here:
// macOS doesn't promise the unit of the event's own time.
//
//export goMouseEvent
func goMouseEvent(button C.int, down C.bool) C.bool {
	name, known := darwinButtons[button]
	f := tapFilter.Load()
	if !known || f == nil {
		return true
	}
	at := time.Since(started)
	if down {
		return C.bool(f.press(name, at))
	}
	return C.bool(f.release(name, at, func() { C.cgSendRelease(button) }))
}
