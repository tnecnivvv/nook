package stack

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
)

// Rename records a shortcut that went back under a new name because its old name was taken.
type Rename struct {
	Old, New string
}

// Dissolve moves every shortcut back to its origin and removes the stack once it is empty.
func (s *Stack) Dissolve() ([]Rename, error) {
	desk, err := userDesktop()
	if err != nil {
		return nil, err
	}
	var renames []Rename
	var errs []error
	for _, it := range slices.Clone(s.Items) {
		dst := it.Origin
		if !isDir(dst) {
			dst = desk
		}
		name := freeName(it.File, func(n string) bool { return exists(filepath.Join(dst, n)) })
		if err := move(filepath.Join(s.dir, itemsDir, it.File), filepath.Join(dst, name)); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", it.File, err))
			continue
		}
		if name != it.File {
			renames = append(renames, Rename{Old: it.File, New: name})
		}
		s.Items = slices.DeleteFunc(s.Items, func(x Item) bool { return x.File == it.File })
		// a failed save is fixed by reconcile on the next start, because the file is already gone from items.
		if err := s.save(); err != nil {
			errs = append(errs, err)
		}
	}
	if len(s.Items) > 0 {
		return renames, errors.Join(errs...)
	}
	return renames, errors.Join(append(errs, s.remove())...)
}

// remove deletes the empty stack: items first, so a folder that still holds files keeps its stack.json.
func (s *Stack) remove() error {
	if err := os.Remove(filepath.Join(s.dir, itemsDir)); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(s.dir, jsonName)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.Remove(s.dir)
}

// DissolveAll dissolves every stack and removes the stacks folder once it is empty.
func DissolveAll() ([]Rename, error) {
	stacks, err := All()
	errs := []error{err}
	var renames []Rename
	for _, s := range stacks {
		r, err := s.Dissolve()
		renames = append(renames, r...)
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
