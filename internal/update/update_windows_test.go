package update

import "testing"

func TestInstallerCommand(t *testing.T) {
	got := installer(`C:\a b\setup.exe`, `C:\Users\A B\Click Guardian`, true).SysProcAttr.CmdLine
	if want := `"C:\a b\setup.exe" /S /UPDATE /PROTECT /D=C:\Users\A B\Click Guardian`; got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
