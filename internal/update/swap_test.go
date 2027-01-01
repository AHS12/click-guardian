package update

import (
	"archive/zip"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"click-guardian/internal/config"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSwap(t *testing.T) {
	no := errors.New("no")
	for _, c := range []struct {
		name              string
		stop, open, works error
		missing           bool // the new version isn't there
		secondStop        error
		want              string
		opened            []string
	}{
		{name: "works", want: "new", opened: []string{"[--stopped --updated]"}},
		{name: "app does not close", stop: no, want: "old", opened: []string{"[--stopped --update-failed]"}},
		{name: "new version is gone", missing: true, want: "old", opened: []string{"[--stopped --update-failed]"}},
		{name: "does not open", open: no, want: "old", opened: []string{"[--stopped --updated]", "[--stopped --update-failed]"}},
		{name: "does not work", works: no, want: "old", opened: []string{"[--stopped --updated]", "[--stopped --update-failed]"}},
		{name: "does not work or close", works: no, secondStop: no, want: "old", opened: []string{"[--stopped --updated]", "[--stopped --update-failed]"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			folder := t.TempDir()
			s := swap{target: filepath.Join(folder, "Click Guardian.app"), dir: filepath.Join(folder, "work")}
			write(t, filepath.Join(s.target, "Contents", "version"), "old")
			if !c.missing {
				write(t, filepath.Join(s.dir, "new", "Click Guardian.app", "Contents", "version"), "new")
			}
			var opened []string
			stops, held := 0, false
			s.log = t.Logf
			s.stop = func() (func(), error) {
				err := c.stop
				if stops++; stops == 2 {
					err = c.secondStop
				}
				if err != nil {
					return nil, err
				}
				held = true
				return func() { held = false }, nil
			}
			s.open = func(options ...string) error {
				if held {
					t.Error("opened while nothing may start")
				}
				opened = append(opened, fmt.Sprint(options))
				if options[1] == Updated {
					return c.open
				}
				return nil
			}
			s.works = func() error { return c.works }

			err := s.run("--stopped")
			if (err == nil) != (c.want == "new") {
				t.Errorf("got error %v", err)
			}
			if b, _ := os.ReadFile(filepath.Join(s.target, "Contents", "version")); string(b) != c.want {
				t.Errorf("the %q version is installed, want %q", b, c.want)
			}
			if !slices.Equal(opened, c.opened) {
				t.Errorf("opened %v, want %v", opened, c.opened)
			}
			if _, err := os.Stat(filepath.Join(s.dir, "old")); err == nil {
				t.Error("the backup is still there")
			}
			if held {
				t.Error("nothing can start any more")
			}
		})
	}
}

func TestReport(t *testing.T) {
	alive := func(int) bool { return true }
	dead := func(int) bool { return false }
	for _, c := range []struct {
		name    string
		before  func()
		running func(int) bool
		ok      bool
	}{
		{"works", func() { Started(); Confirm(nil) }, alive, true},
		{"works, and was closed", func() { Started(); Confirm(nil) }, dead, true},
		{"says it doesn't work", func() { Started(); Confirm(errors.New("no")) }, alive, false},
		{"crashed", Started, dead, false},
		{"hangs", Started, alive, false},
		{"never started", func() {}, alive, false},
	} {
		config.Dir = t.TempDir()
		c.before()
		if err := waitForReport(150*time.Millisecond, c.running); (err == nil) != c.ok {
			t.Errorf("%s: got %v", c.name, err)
		}
		forgetReport()
		if windowPID() != 0 || read(resultFile) != "" {
			t.Errorf("%s: the report is still there", c.name)
		}
	}
	config.Dir = ""
}

func TestUnpack(t *testing.T) {
	type file struct {
		name string
		mode fs.FileMode
	}
	app := []file{{"A.app/", fs.ModeDir | 0o755}, {"A.app/Contents/MacOS/a", 0o755}, {"A.app/Contents/Info.plist", 0o644}}
	for _, c := range []struct {
		name  string
		files []file
		ok    bool
	}{
		{"an app", app, true},
		{"nothing", nil, false},
		{"a path that leads outside", append(slices.Clone(app), file{"A.app/../../evil", 0o644}), false},
		{"an absolute path", append(slices.Clone(app), file{"/evil", 0o644}), false},
		{"a Windows path", append(slices.Clone(app), file{`A.app\..\..\evil`, 0o644}), false},
		{"a link", append(slices.Clone(app), file{"A.app/link", fs.ModeSymlink | 0o777}), false},
		{"something beside the app", append(slices.Clone(app), file{"B.app/b", 0o644}), false},
		{"no app", []file{{"a", 0o644}}, false},
		{"a file for an app", []file{{"A.app", 0o644}}, false},
	} {
		folder := t.TempDir()
		path := filepath.Join(folder, "app.zip")
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		z := zip.NewWriter(f)
		for _, entry := range c.files {
			h := &zip.FileHeader{Name: entry.name}
			h.SetMode(entry.mode)
			w, err := z.CreateHeader(h)
			if err != nil {
				t.Fatal(err)
			}
			if !entry.mode.IsDir() {
				w.Write([]byte("text"))
			}
		}
		z.Close()
		f.Close()

		to := filepath.Join(folder, "work", "new", "Renamed.app")
		if err := unpack(path, to); (err == nil) != c.ok {
			t.Errorf("%s: got %v", c.name, err)
		}
		if _, err := os.Stat(filepath.Join(to, "Contents", "MacOS", "a")); c.ok && err != nil {
			t.Error(err)
		}
		if found, _ := filepath.Glob(filepath.Join(folder, "evil")); found != nil {
			t.Errorf("%s: wrote outside the app", c.name)
		}
	}
}

func TestBundle(t *testing.T) {
	const program = "/Contents/MacOS/click-guardian"
	for exe, want := range map[string]string{
		"/Applications/Click Guardian.app" + program:                               "/Applications/Click Guardian.app",
		"/Users/a/Apps/Renamed.app" + program:                                      "/Users/a/Apps/Renamed.app",
		"/Volumes/Click Guardian/Click Guardian.app" + program:                     "",
		"/private/var/folders/x/AppTranslocation/1/d/Click Guardian.app" + program: "",
		"/Applications/A.app/Contents/Helpers/B.app/Contents/MacOS/b":              "",
		"/Users/a/code/click-guardian/dist/dev/click-guardian":                     "",
	} {
		if got, err := bundle(exe); got != want || (err == nil) != (want != "") {
			t.Errorf("%s: got %q, %v", exe, got, err)
		}
	}
}
