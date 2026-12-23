package stack

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateFrom(t *testing.T) {
	tests := []struct {
		name   string
		paths  []string
		want   []string // in the stack, none without one
		failed int
	}{
		{"two", []string{"Steam.lnk", "Raft.url"}, []string{"Steam.lnk", "Raft.url"}, 0},
		{"target first, then the dragged ones", []string{"b.lnk", "Steam.lnk", "Raft.url"}, []string{"b.lnk", "Steam.lnk", "Raft.url"}, 0},
		{"one of three is gone", []string{"b.lnk", "gone.lnk", "Raft.url"}, []string{"b.lnk", "Raft.url"}, 1},
		{"the dragged one is gone", []string{"Steam.lnk", "gone.lnk"}, nil, 1},
		{"the target is gone", []string{"gone.lnk", "Steam.lnk"}, nil, 1},
		{"both are gone", []string{"gone.lnk", "gone too.lnk"}, nil, 2},
		{"not a shortcut", []string{"Steam.lnk", "notes.txt"}, nil, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := useDataDir(t)
			files := []string{"Steam.lnk", "Raft.url", "b.lnk", "notes.txt"}
			d := testDesktops(t, files...)
			var paths []string
			for _, p := range tt.paths {
				paths = append(paths, filepath.Join(d.user, p))
			}
			s, added, failed, err := createFrom(paths, d)
			if (err != nil) != (tt.failed > 0) || len(failed) != tt.failed || len(added) != len(tt.want) {
				t.Errorf("added %v, failed %v, %v", added, failed, err)
			}
			if (s != nil) != (tt.want != nil) {
				t.Fatalf("stack %v", s)
			}
			if s != nil {
				wantItems(t, s, tt.want...)
				for i, f := range tt.want {
					wantFile(t, s.ItemPath(i), f)
				}
				return
			}
			// everything lies on the desktop as before.
			for _, f := range files {
				wantFile(t, filepath.Join(d.user, f), f)
			}
			if left, err := os.ReadDir(root); err != nil || len(left) != 0 {
				t.Errorf("%d stack folders left, %v", len(left), err)
			}
		})
	}
}
