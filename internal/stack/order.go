package stack

import "slices"

// Move puts shortcut i at place to and saves the order.
// The old order stays on an error.
func (s *Stack) Move(i, to int) error {
	old := s.Items
	items := slices.Clone(old)
	it := items[i]
	s.Items = slices.Insert(slices.Delete(items, i, i+1), to, it)
	if err := s.save(); err != nil {
		s.Items = old
		return err
	}
	return nil
}
