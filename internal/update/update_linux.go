package update

import "errors"

// The window only opens the download page: packages belong to the system's package
// manager, and the AppImage is replaced by hand.

func fileName(string) string { return "" }

func canInstall() bool { return false }

func install(*Release, bool) error { return errors.New("not available on this system") }

func cleanInstall() {}
