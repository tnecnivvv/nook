package stack

import "errors"

// CreateFrom makes a stack of shortcuts from the user's desktop.
// With less than two moved they go back and there is no stack.
func CreateFrom(paths []string) (s *Stack, added []Added, failed []string, err error) {
	d, err := findDesktops()
	if err != nil {
		return nil, nil, paths, err
	}
	return createFrom(paths, d)
}

// createFrom is CreateFrom with d as the desktops.
// Note: a shortcut that can't go back stays, and the stack with it.
func createFrom(paths []string, d desktops) (s *Stack, added []Added, failed []string, err error) {
	s, err = Create("")
	if err != nil {
		return nil, nil, paths, err
	}
	added, failed, err = s.addAll(paths, d)
	if len(added) > 1 {
		return s, added, failed, err
	}
	_, e := s.dissolve(d.user)
	err = errors.Join(err, e)
	if len(s.Items) > 0 {
		return s, added, failed, err
	}
	return nil, nil, failed, err
}
