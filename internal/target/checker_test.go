package target

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"nook/internal/win"
)

func TestChecker(t *testing.T) {
	dir := t.TempDir()
	c := NewChecker[string](0, win.WmApp)
	for _, key := range []string{"a", "b", "a"} {
		c.Add(key, filepath.Join(dir, key+".txt"), true)
	}
	if len(c.waiting) != 2 {
		t.Fatalf("%d waiting, want 2, because a key waits only once", len(c.waiting))
	}
	c.Run()
	// comes while the first batch runs, so it waits for the next one.
	c.Add("a", filepath.Join(dir, "a.txt"), true)
	c.Run()
	if len(c.waiting) != 1 {
		t.Fatalf("%d waiting while a batch runs, want 1", len(c.waiting))
	}
	var got []string
	for end := time.Now().Add(5 * time.Second); len(got) < 3 && time.Now().Before(end); time.Sleep(time.Millisecond) {
		for _, r := range c.Take() {
			got = append(got, r.Key)
		}
	}
	if want := []string{"a", "b", "a"}; !slices.Equal(got, want) {
		t.Errorf("results %q, want %q", got, want)
	}
}

func TestCheckerSearch(t *testing.T) {
	tests := []struct {
		name  string
		first bool
		then  bool
		want  bool
	}{
		{"no search twice", false, false, false},
		{"search comes later", false, true, true},
		{"search stays", true, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewChecker[string](0, win.WmApp)
			c.Add("a", "a.lnk", tt.first)
			c.Add("a", "a.lnk", tt.then)
			if len(c.waiting) != 1 || c.waiting[0].search != tt.want {
				t.Errorf("waiting %+v, want one job with search %v", c.waiting, tt.want)
			}
		})
	}
}
