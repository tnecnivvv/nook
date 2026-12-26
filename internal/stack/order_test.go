package stack

import (
	"os"
	"testing"
)

func TestMove(t *testing.T) {
	tests := []struct {
		name  string
		i, to int
		want  []string
	}{
		{"to the start", 2, 0, []string{"c.url", "a.url", "b.url", "d.url"}},
		{"to the end", 1, 3, []string{"a.url", "c.url", "d.url", "b.url"}},
		{"one further", 0, 1, []string{"b.url", "a.url", "c.url", "d.url"}},
		{"same place", 2, 2, []string{"a.url", "b.url", "c.url", "d.url"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStack(t, t.TempDir(), "a.url", "b.url", "c.url", "d.url")
			if err := s.Move(tt.i, tt.to); err != nil {
				t.Fatal(err)
			}
			wantItems(t, s, tt.want...)
			// loading matches the list to the folder, which must keep the order.
			if err := s.Reconcile(); err != nil {
				t.Fatal(err)
			}
			wantItems(t, s, tt.want...)
			for i, f := range tt.want {
				wantFile(t, s.ItemPath(i), f)
			}
		})
	}
}

func TestMoveNotSaved(t *testing.T) {
	s := newTestStack(t, t.TempDir(), "a.url", "b.url", "c.url")
	if err := os.RemoveAll(s.dir); err != nil {
		t.Fatal(err)
	}
	if err := s.Move(0, 2); err == nil {
		t.Fatal("saved without a folder")
	}
	for i, want := range []string{"a.url", "b.url", "c.url"} {
		if s.Items[i].File != want {
			t.Errorf("entry %d is %s, want %s", i, s.Items[i].File, want)
		}
	}
}
