package stack

import (
	"errors"
	"fmt"
	"path/filepath"
)

// Transfer moves the i-th shortcut to the end of another stack.
// It keeps its origin and gets a free name there.
// Like in [Stack.Remove] an error with a path means that only saving failed.
func (s *Stack) Transfer(i int, to *Stack) (Back, error) {
	it := s.Items[i]
	items := filepath.Join(to.dir, itemsDir)
	name := freeName(it.File, func(n string) bool { return exists(filepath.Join(items, n)) })
	b := Back{File: it.File, Path: filepath.Join(items, name)}
	// moved before the saves, reconcile finds the file if nook stops between.
	if err := move(s.ItemPath(i), b.Path); err != nil {
		return Back{}, fmt.Errorf("%s: %w", it.File, err)
	}
	to.Items = append(to.Items, Item{File: name, Origin: it.Origin})
	return b, errors.Join(to.save(), s.drop(i))
}
