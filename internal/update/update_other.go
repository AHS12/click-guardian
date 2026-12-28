//go:build !windows

package update

import "errors"

// The window only opens the download page. On macOS each update needs the Accessibility
// permission again, as the app has no certificate, so protection would stop without a
// word. On Linux, packages belong to the system's package manager.

func fileName(string) string { return "" }

func canInstall() bool { return false }

func install(string, bool) error { return errors.New("not available on this system") }
