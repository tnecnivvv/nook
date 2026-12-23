package stack

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var (
	// ErrNotShortcut is returned for anything other than a .lnk or .url file.
	ErrNotShortcut = errors.New("only .lnk and .url files can go into a stack")
	// ErrPublicDesktop is returned for shortcuts on the desktop all users share.
	ErrPublicDesktop = errors.New("shortcuts from the public desktop can't go into a stack yet")
	// ErrNotDesktop is returned for files that are not on the user's desktop.
	ErrNotDesktop = errors.New("only shortcuts from the desktop can go into a stack")
)

// Added is a shortcut that went into a stack.
type Added struct {
	Path string // where it was
	File string // its name in the stack, a new one if the old one was taken
}

// desktops are the two folders explorer shows as one desktop.
type desktops struct{ user, public string }

func findDesktops() (desktops, error) {
	user, err := userDesktop()
	if err != nil {
		return desktops{}, err
	}
	// without it the shortcuts there count as not on the desktop.
	public, _ := publicDesktop()
	return desktops{user: user, public: public}, nil
}

// Accepts reports whether all files can go into a stack, false for none.
func Accepts(paths []string) bool {
	d, err := findDesktops()
	return err == nil && d.accept(paths)
}

// AddAll moves shortcuts from the user's desktop to the end of the stack.
// One that fails stays where it is and is named in failed.
func (s *Stack) AddAll(paths []string) (added []Added, failed []string, err error) {
	d, err := findDesktops()
	if err != nil {
		return nil, paths, err
	}
	return s.addAll(paths, d)
}

func (d desktops) accept(paths []string) bool {
	for _, p := range paths {
		if d.check(p) != nil {
			return false
		}
	}
	return len(paths) > 0
}

// check returns why a file can't go into a stack.
// The file itself comes last, a folder on the network can be slow.
func (d desktops) check(path string) error {
	if !isShortcut(path) {
		return ErrNotShortcut
	}
	switch dir := filepath.Dir(path); {
	case sameDir(dir, d.user):
	case d.public != "" && sameDir(dir, d.public):
		return ErrPublicDesktop
	default:
		return ErrNotDesktop
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return ErrNotShortcut
	}
	return nil
}

// addAll is AddAll with d as the desktops.
func (s *Stack) addAll(paths []string, d desktops) (added []Added, failed []string, err error) {
	var errs []error
	for _, p := range paths {
		name, err := s.add(p, d)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", filepath.Base(p), err))
		}
		// a name with an error means that only saving failed.
		if name == "" {
			failed = append(failed, p)
			continue
		}
		added = append(added, Added{Path: p, File: name})
	}
	return added, failed, errors.Join(errs...)
}

// add moves one shortcut into the stack and returns its name there.
func (s *Stack) add(path string, d desktops) (string, error) {
	if err := d.check(path); err != nil {
		return "", err
	}
	items := filepath.Join(s.dir, itemsDir)
	name := freeName(filepath.Base(path), func(n string) bool { return exists(filepath.Join(items, n)) })
	// moved before the save, reconcile finds the file if nook stops between.
	if err := move(path, filepath.Join(items, name)); err != nil {
		return "", err
	}
	s.Items = append(s.Items, Item{File: name, Origin: filepath.Dir(path)})
	return name, s.save()
}
