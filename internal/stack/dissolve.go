package stack

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Rename records a shortcut that went back under a new name because its old name was taken.
type Rename struct {
	Old, New string
}

// Dissolve moves every shortcut back to its origin and removes the stack once it is empty; a shortcut that can't be moved stays in the stack.
func (s *Stack) Dissolve() ([]Back, error) {
	desk, err := userDesktop()
	if err != nil {
		return nil, err
	}
	return s.dissolve(desk)
}

// Gone reports whether the stack was dissolved completely, so its folder is no longer there.
func (s *Stack) Gone() bool { return !exists(s.dir) }

func (s *Stack) dissolve(desk string) ([]Back, error) {
	var backs []Back
	var errs []error
	for i := 0; i < len(s.Items); {
		b, err := s.moveBack(i, desk)
		if err != nil {
			errs = append(errs, err)
		}
		if b.Path == "" {
			i++
			continue
		}
		backs = append(backs, b)
	}
	if len(s.Items) > 0 {
		return backs, errors.Join(errs...)
	}
	return backs, errors.Join(append(errs, s.remove())...)
}

// remove deletes the empty stack or what is left of one: items first, so a folder that still holds files keeps its stack.json.
func (s *Stack) remove() error {
	for _, name := range []string{itemsDir, jsonName, jsonTmp} {
		if err := os.Remove(filepath.Join(s.dir, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return os.Remove(s.dir)
}

// DissolveAll dissolves every stack and removes the stacks folder once it is empty.
func DissolveAll() ([]Rename, error) {
	stacks, err := All()
	errs := []error{err}
	var renames []Rename
	for _, s := range stacks {
		backs, err := s.Dissolve()
		for _, b := range backs {
			if name := filepath.Base(b.Path); name != b.File {
				renames = append(renames, Rename{Old: b.File, New: name})
			}
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("stack %s: %w", s.ID, err))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return renames, err
	}
	root, err := Root()
	if err != nil {
		return renames, err
	}
	if err := os.Remove(root); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return renames, err
	}
	return renames, nil
}
