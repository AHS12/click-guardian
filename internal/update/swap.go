package update

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Options that the window is opened with after an update. The version that is installed
// gets them from the one before it, so they have to keep their meaning.
const (
	Updated = "--updated"       // report whether this version works
	Failed  = "--update-failed" // the old version is back
)

// swap replaces an app with a new version, and puts the old one back if that doesn't work.
type swap struct {
	target string // the app
	dir    string // beside it, with the new version in "new"

	stop  func() (release func(), err error) // ends the app, and keeps it from starting until release
	open  func(options ...string) error
	works func() error // waits for the new version to say that it works
	log   func(format string, args ...any)
}

func (s swap) run(option string) error {
	name := filepath.Base(s.target)
	fresh, old, bad := filepath.Join(s.dir, "new", name), filepath.Join(s.dir, "old", name), filepath.Join(s.dir, "bad", name)

	release, err := s.stop()
	if err != nil {
		return s.giveUp(option, fmt.Errorf("the app did not close: %w", err))
	}
	s.log("the app has closed")
	if err = move(s.target, old); err == nil {
		if err = move(fresh, s.target); err != nil {
			if back := move(old, s.target); back != nil {
				err = errors.Join(err, fmt.Errorf("the old version is still in %s: %w", old, back))
			} else {
				os.RemoveAll(s.dir)
			}
		}
	}
	release()
	if err != nil {
		return s.giveUp(option, err)
	}

	s.log("replaced, opening the new version")
	if err = s.open(option, Updated); err == nil {
		err = s.works()
	}
	if err == nil {
		s.log("the new version works")
		os.RemoveAll(s.dir)
		return nil
	}

	s.log("putting the old version back: %v", err)
	release, stopped := s.stop()
	if stopped != nil {
		s.log("the new version did not close: %v", stopped) // its files can be moved regardless
	}
	back := move(s.target, bad)
	if back == nil {
		if back = move(old, s.target); back != nil {
			back = errors.Join(back, move(bad, s.target)) // better than no app at all
		}
	}
	if stopped == nil {
		release()
	}
	if back != nil {
		return errors.Join(err, fmt.Errorf("the old version is still in %s: %w", old, back))
	}
	os.RemoveAll(s.dir)
	return s.giveUp(option, err)
}

// giveUp opens the old version again, which says that the update failed.
func (s swap) giveUp(option string, err error) error {
	return errors.Join(err, s.open(option, Failed))
}

func move(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.Rename(from, to)
}
