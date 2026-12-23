package stack

import (
	"errors"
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
	_, e := s.dissolve(d.user)
	err = errors.Join(err, e)
	if len(s.Items) > 0 {
		return added, failed, err
	}
	return nil, failed, err
}
