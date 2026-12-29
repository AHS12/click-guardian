//go:build !windows && !linux && !(darwin && cgo)

package hooks

import (
	"errors"
	"time"
)

type unsupportedHook struct{}

func newPlatformHook() MouseHook { return unsupportedHook{} }

func (unsupportedHook) Start(time.Duration, chan string) error {
	return errors.New("mouse hooking is not supported on this system")
}
func (unsupportedHook) Stop() error                  { return nil }
func (unsupportedHook) GetBlockedCount() int         { return 0 }
func (unsupportedHook) ResetBlockedCount()           {}
func (unsupportedHook) IsSupported() bool            { return false }
func (unsupportedHook) SetProtectedButtons([]string) {}
func (unsupportedHook) SetDragFix(bool, int, int)    {}
func (unsupportedHook) SetScrollDelay(int)           {}
func (unsupportedHook) Alive(time.Duration) bool     { return true }
