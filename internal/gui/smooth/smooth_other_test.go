//go:build !windows

package smooth

// Virtual screens have 60 Hz or none, which would leave the pacer out of the measurement.
func init() { screenRate = func() int { return 120 } }
