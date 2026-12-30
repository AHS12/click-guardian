package background

const permissionHelp = "Allow Click Guardian Background in System Settings > Privacy & Security > Accessibility. " +
	"Protection starts once you have. If it is on already, remove it from the list and add it again."

const passwordHelp = "" // no password: the hook shows the system's own request

func allowForeground(int) {}

func keepOutV1(bool) error { return nil } // it was for Windows only

func askPermission() error { return nil }
