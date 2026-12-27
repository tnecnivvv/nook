package stack

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
)

// Fill moves shortcuts into a new stack; got is like in [Stack.AddAll].
// With less than two moved they go back and the stack is removed.
// Note: a shortcut that can't go back stays, and the stack with it.
func (s *Stack) Fill(paths []string, got Fetched) (added []Added, failed []string, err error) {
	d, err := findDesktops()
	if err != nil {
		return nil, paths, err
	}
	return s.fill(paths, d, got)
}

// fill is Fill with d as the desktops.
func (s *Stack) fill(paths []string, d desktops, got Fetched) (added []Added, failed []string, err error) {
	left := slices.DeleteFunc(slices.Clone(paths), func(p string) bool { return errors.Is(got[p].err, errDeclined) })
	if len(left) < 2 {
		// a shortcut that would only go back again keeps its place.
		left = slices.DeleteFunc(left, func(p string) bool { return !d.isPublic(p) })
	}
	added, failed, err = s.addAll(left, d, got)
	if len(added) > 1 {
		return added, failed, err
	}
	added, err = s.undo(added, d, err)
	return added, failed, err
}

// FillFrom moves a shortcut of the desktop and one of another stack into s.
// s is new; when one of them can't be moved both go back and s is removed.
// The path of the result is empty when the shortcut stayed in the other stack.
// Note: a desktop shortcut that can't go back stays in added, and s with it.
func (s *Stack) FillFrom(path string, from *Stack, file string, got Fetched) (added []Added, b Back, err error) {
	d, err := findDesktops()
	if err != nil {
		return nil, Back{}, errors.Join(err, s.remove())
	}
	return s.fillFrom(path, d, from, file, got)
}

// fillFrom is FillFrom with d as the desktops.
func (s *Stack) fillFrom(path string, d desktops, from *Stack, file string, got Fetched) (added []Added, b Back, err error) {
	added, _, err = s.addAll([]string{path}, d, got)
	if len(added) > 0 {
		var e error
		b, e = from.transferFile(file, s)
		err = errors.Join(err, e)
		if b.Path != "" {
			return added, b, err
		}
	}
	added, err = s.undo(added, d, err)
	return added, Back{}, err
}

// transferFile is Transfer for a file name, the list can have changed.
func (s *Stack) transferFile(file string, to *Stack) (Back, error) {
	i := slices.IndexFunc(s.Items, func(it Item) bool { return it.File == file })
	if i < 0 {
		return Back{}, fmt.Errorf("%s: %w", file, fs.ErrNotExist)
	}
	return s.Transfer(i, to)
}

// undo moves the shortcuts of a new stack back and removes it.
// It returns added only when one of them had to stay.
func (s *Stack) undo(added []Added, d desktops, err error) ([]Added, error) {
	_, e := s.dissolve(d.user)
	if err = errors.Join(err, e); len(s.Items) > 0 {
		return added, err
	}
	return nil, err
}
