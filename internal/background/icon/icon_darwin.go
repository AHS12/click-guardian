package icon

import _ "embed"

// Tray is only a shape: macOS draws it black or white to suit the menu bar.
//
//go:embed tray_mac.png
var Tray []byte
