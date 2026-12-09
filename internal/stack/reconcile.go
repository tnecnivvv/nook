package stack

import (
	"slices"
	"strings"
)

// reconcile drops entries whose file is gone and appends files without an entry in name order, with origin as their origin.
func reconcile(items []Item, files []string, origin string) ([]Item, bool) {
	present := make(map[string]bool, len(files))
	for _, f := range files {
		present[strings.ToLower(f)] = true
	}
	out := make([]Item, 0, len(files))
	known := make(map[string]bool, len(items))
	for _, it := range items {
		k := strings.ToLower(it.File)
		if !present[k] || known[k] {
			continue
		}
		known[k] = true
		out = append(out, it)
	}
	var added []string
	for _, f := range files {
		if !known[strings.ToLower(f)] {
			added = append(added, f)
		}
	}
	slices.SortFunc(added, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	for _, f := range added {
		out = append(out, Item{File: f, Origin: origin})
	}
	return out, len(out) != len(items) || len(added) > 0
}
