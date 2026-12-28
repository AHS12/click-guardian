// Package hooks blocks accidental double clicks with each system's own mouse hook.
package hooks

import (
	"errors"
	"time"
)

// ErrPermission means the system hasn't allowed the app to filter the mouse yet.
var ErrPermission = errors.New("permission needed to filter the mouse")

// MouseHook filters the mouse while it is started. One goroutine at a time may use it.
type MouseHook interface {
	Start(delay time.Duration, logChan chan string) error
	Stop() error
	GetBlockedCount() int
	ResetBlockedCount()
	IsSupported() bool
	// These take effect the next time the hook starts.
	SetProtectedButtons(buttons []string)
	SetDragFix(enabled bool, thresholdMs, pauseSeconds int)
	SetScrollDelay(delayMs int) // 0 lets every scroll pass
	// Alive reports whether the hook still responds within the timeout.
	Alive(timeout time.Duration) bool
}

// MouseButton is a button that can be protected.
type MouseButton struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

// NewMouseHook creates a new mouse hook for the current platform
func NewMouseHook() MouseHook {
	return newPlatformHook()
}
