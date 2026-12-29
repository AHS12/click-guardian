package platform

import "golang.org/x/sys/windows"

// ShowMessageBox shows a message in a box of the system's own.
func ShowMessageBox(title, message string) {
	t, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return
	}
	m, err := windows.UTF16PtrFromString(message)
	if err != nil {
		return
	}
	windows.MessageBox(0, m, t, windows.MB_OK|windows.MB_SETFOREGROUND)
}
