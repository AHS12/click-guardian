//go:build !windows

package hooks

import "time"

// filtered holds what the Linux and macOS hooks have in common.
type filtered struct {
	protected map[string]bool
	dragFix   bool
	threshold time.Duration
	scroll    time.Duration // the wheel's delay, or 0
	f         *filter
	running   bool
}

func (h *filtered) SetProtectedButtons(buttons []string) {
	h.protected = map[string]bool{}
	for _, b := range buttons {
		h.protected[b] = true
	}
}

// SetDragFix leaves the pause out: it is for windows running as administrator, which
// only Windows keeps apart.
func (h *filtered) SetDragFix(enabled bool, thresholdMs, _ int) {
	h.dragFix, h.threshold = enabled, time.Duration(thresholdMs)*time.Millisecond
}

func (h *filtered) SetScrollDelay(delayMs int) {
	h.scroll = time.Duration(delayMs) * time.Millisecond
}

func (h *filtered) newFilter(delay time.Duration, logChan chan string) {
	h.f = &filter{delay: delay, protected: h.protected, dragFix: h.dragFix, threshold: h.threshold,
		blocked: h.GetBlockedCount(),
		log: func(s string) {
			select {
			case logChan <- s:
			default: // never hold up the mouse for the log
			}
		}}
}

func (h *filtered) GetBlockedCount() int {
	if h.f == nil {
		return 0
	}
	return h.f.count()
}

func (h *filtered) ResetBlockedCount() {
	if h.f != nil {
		h.f.mu.Lock()
		h.f.blocked = 0
		h.f.mu.Unlock()
	}
}

// Alive reports whether the rules still answer.
func (h *filtered) Alive(timeout time.Duration) bool {
	if !h.running {
		return true
	}
	answered := make(chan struct{})
	go func() {
		h.f.count()
		close(answered)
	}()
	select {
	case <-answered:
		return true
	case <-time.After(timeout):
		return false
	}
}

// GetMouseButtons returns the buttons that can be protected.
func GetMouseButtons() []MouseButton {
	return []MouseButton{
		{Name: "Left Mouse Button", ID: "left"},
		{Name: "Right Mouse Button", ID: "right"},
		{Name: "Middle Mouse Button", ID: "middle"},
		{Name: "Back Button", ID: "xbutton1"},
		{Name: "Forward Button", ID: "xbutton2"},
	}
}
