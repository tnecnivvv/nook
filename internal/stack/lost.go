package stack

import "slices"

// Lost drops the entry of a file that is no longer in the stack's folder.
// It reports false, and changes nothing, while the file is still there.
// Like in [Stack.Remove] an error with true means that only saving failed.
func (s *Stack) Lost(file string) (bool, error) {
	i := slices.IndexFunc(s.Items, func(it Item) bool { return it.File == file })
	if i < 0 || exists(s.ItemPath(i)) {
		return false, nil
	}
	return true, s.drop(i)
}
