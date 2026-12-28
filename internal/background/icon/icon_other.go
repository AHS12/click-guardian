//go:build !windows

package icon

import _ "embed"

//go:embed tray.png
var Tray []byte
