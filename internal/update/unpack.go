package update

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// unpack unpacks a zip with one app in it to app, whatever the app is called in the zip.
// Ours has only files and folders, so it refuses links and anything else.
func unpack(path, app string) error {
	z, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer z.Close()
	top := ""
	for _, f := range z.File {
		name := strings.TrimSuffix(f.Name, "/")
		if strings.Contains(name, `\`) || !filepath.IsLocal(filepath.FromSlash(name)) {
			return fmt.Errorf("the zip has an unsafe path: %q", f.Name)
		}
		first, rest, _ := strings.Cut(name, "/")
		if top == "" {
			top = first
		}
		if first != top || !strings.HasSuffix(first, ".app") {
			return fmt.Errorf("the zip has more than the app in it: %q", f.Name)
		}
		to := filepath.Join(app, filepath.FromSlash(rest))
		switch mode := f.Mode(); {
		case mode.IsDir():
			err = os.MkdirAll(to, 0o755)
		case mode.IsRegular() && rest != "":
			err = unpackFile(f, to)
		default:
			err = fmt.Errorf("the zip has something other than a file: %q", f.Name)
		}
		if err != nil {
			return err
		}
	}
	if top == "" {
		return fmt.Errorf("the zip is empty")
	}
	return nil
}

func unpackFile(f *zip.File, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	w, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, f.Mode().Perm()|0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, r); err != nil {
		w.Close()
		return err
	}
	return w.Close()
}
