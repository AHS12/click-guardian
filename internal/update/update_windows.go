package update

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func fileName(version string) string {
	return "click-guardian-" + version + "-windows-setup.exe"
}

// canInstall reports whether the setup program installed this copy, which left its
// uninstaller. The MSI needs an administrator, and a copy from the zip isn't installed.
func canInstall() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(filepath.Dir(exe), "uninstall.exe"))
	return err == nil
}

// install runs the setup program, which closes this one when it is ready. If it can't
// start or gives up early, this one is still there to say so.
func install(r *Release, protecting bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return installer(r.path, filepath.Dir(exe), protecting).Run()
}

func cleanInstall() {}

func installer(path, folder string, protecting bool) *exec.Cmd {
	options := "/S /UPDATE"
	if protecting {
		options += " /PROTECT"
	}
	cmd := exec.Command(path)
	// NSIS wants /D last and without quotes, even if there are spaces in it
	cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: fmt.Sprintf(`"%s" %s /D=%s`, path, options, folder)}
	return cmd
}
