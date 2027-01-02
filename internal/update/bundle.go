package update

import (
	"errors"
	"strings"
)

// bundle returns the Mac app that a program is in, if that app can be replaced.
func bundle(exe string) (string, error) {
	app, _, ok := strings.Cut(exe, ".app/Contents/MacOS/")
	switch {
	case !ok || strings.Contains(app, ".app/"):
		return "", errors.New("not running from the app")
	case strings.HasPrefix(app, "/Volumes/") || strings.Contains(app, "/AppTranslocation/"):
		// In the disk image, or in the copy that macOS makes of an app that was never
		// moved out of Downloads
		return "", errors.New("the app has to be moved to Applications first")
	}
	return app + ".app", nil
}
