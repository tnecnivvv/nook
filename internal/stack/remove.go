package stack

import (
	"fmt"
	"path/filepath"
	"slices"

	"nook/internal/win"
)

// Back is a shortcut that went back to where it came from.
type Back struct {
	File string // its name in the stack
	Path string // where it is now, under another name if the old one was taken
}

// OnDesktop reports whether the shortcut lies on the user's desktop now.
func (b Back) OnDesktop() bool {
	desk, err := userDesktop()
	return err == nil && sameDir(filepath.Dir(b.Path), desk)
}

// Remove moves the i-th shortcut back to its origin, or to the desktop when that folder is gone; the stack stays, even without shortcuts, and an error with a path means that only saving failed.
func (s *Stack) Remove(i int) (Back, error) {
	desk, err := userDesktop()
	if err != nil {
		return Back{}, err
	}
	return s.moveBack(i, desk)
}

// ToDesktop moves the i-th shortcut to the user's desktop, wherever it came from.
// Like in [Stack.Remove] an error with a path means that only saving failed.
func (s *Stack) ToDesktop(i int) (Back, error) {
	desk, err := userDesktop()
	if err != nil {
		return Back{}, err
	}
	return s.moveInto(i, desk)
}

// Delete moves the i-th shortcut to the recycle bin; the stack stays, even without shortcuts.
func (s *Stack) Delete(i int) error {
	if err := win.Recycle(s.ItemPath(i)); err != nil {
		return fmt.Errorf("%s: %w", s.Items[i].File, err)
	}
	return s.drop(i)
}

// moveBack is Remove with desk as the desktop.
func (s *Stack) moveBack(i int, desk string) (Back, error) {
	dir := s.Items[i].Origin
	if !isDir(dir) {
		dir = desk
	}
	return s.moveInto(i, dir)
}

// moveInto moves the i-th shortcut into dir, under a free name.
func (s *Stack) moveInto(i int, dir string) (Back, error) {
	it := s.Items[i]
	name := freeName(it.File, func(n string) bool { return exists(filepath.Join(dir, n)) })
	b := Back{File: it.File, Path: filepath.Join(dir, name)}
	if err := move(s.ItemPath(i), b.Path); err != nil {
		return Back{}, fmt.Errorf("%s: %w", it.File, err)
	}
	return b, s.drop(i)
}

// drop takes the i-th entry out of the list after its file is gone; a failed save is fixed by reconcile on the next start.
func (s *Stack) drop(i int) error {
	s.Items = slices.Delete(s.Items, i, i+1)
	return s.save()
}
