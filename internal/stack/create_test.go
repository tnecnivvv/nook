package stack

import (
	"os"
	"path/filepath"
	"testing"

	"nook/internal/win"
)

func TestFill(t *testing.T) {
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
			s, err := Create("")
			if err != nil {
				t.Fatal(err)
			}
			added, failed, err := s.fill(paths, d, nil)
			if (err != nil) != (tt.failed > 0) || len(failed) != tt.failed || len(added) != len(tt.want) {
				t.Errorf("added %v, failed %v, %v", added, failed, err)
			}
			if s.Gone() != (tt.want == nil) {
				t.Fatalf("stack holds %v", s.Items)
			}
			if !s.Gone() {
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

func TestFillFrom(t *testing.T) {
	tests := []struct {
		name   string
		path   string // P is the public desktop, U the user's
		file   string
		move   mover // for the public desktop
		locked bool  // the dragged file can't be moved
		want   []string
		err    bool
	}{
		{name: "both", path: "U/Steam.lnk", file: "Raft.url", want: []string{"Steam.lnk", "Raft.url"}},
		{name: "same name", path: "U/Raft.url", file: "Raft.url", want: []string{"Raft.url", "Raft (2).url"}},
		{name: "the icon is gone", path: "U/gone.lnk", file: "Raft.url", err: true},
		{name: "the icon is no shortcut", path: "U/notes.txt", file: "Raft.url", err: true},
		{name: "the dragged one is locked", path: "U/Steam.lnk", file: "Raft.url", locked: true, err: true},
		{name: "the dragged one left the stack", path: "U/Steam.lnk", file: "gone.url", err: true},
		{name: "public, accepted", path: "P/Epic.lnk", file: "Raft.url", move: moveSome(9, nil), want: []string{"Epic.lnk", "Raft.url"}},
		{name: "public, declined", path: "P/Epic.lnk", file: "Raft.url", move: moveSome(0, win.ErrStopped)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, origin := useDataDir(t), t.TempDir()
			d := testDesktops(t, "Steam.lnk", "Raft.url", "notes.txt")
			write(t, filepath.Join(d.public, "Epic.lnk"), "Epic.lnk")
			from := newTestStack(t, origin, "a.url", "Raft.url", "b.url")
			dir := d.user
			if tt.path[0] == 'P' {
				dir = d.public
			}
			path := filepath.Join(dir, tt.path[2:])
			if tt.locked {
				lock(t, from.ItemPath(1))
			}
			s, err := Create("")
			if err != nil {
				t.Fatal(err)
			}
			added, b, err := s.fillFrom(path, d, from, tt.file, s.fetch([]string{path}, d, tt.move))
			if (err != nil) != tt.err {
				t.Errorf("error %v", err)
			}
			if tt.want == nil {
				// both lie where they were and nothing is left of the new stack.
				if added != nil || b.Path != "" || !s.Gone() {
					t.Errorf("added %v, back %+v, stack holds %v", added, b, s.Items)
				}
				wantItems(t, from, "a.url", "Raft.url", "b.url")
				for _, f := range []string{"Steam.lnk", "Raft.url", "notes.txt"} {
					wantFile(t, filepath.Join(d.user, f), f)
				}
				wantFile(t, filepath.Join(d.public, "Epic.lnk"), "Epic.lnk")
				if left, err := os.ReadDir(root); err != nil || len(left) != 0 {
					t.Errorf("%d stack folders left, %v", len(left), err)
				}
				return
			}
			if len(added) != 1 || added[0].Path != path || b != (Back{File: tt.file, Path: s.ItemPath(1)}) {
				t.Errorf("added %v, back %+v", added, b)
			}
			wantItems(t, from, "a.url", "b.url")
			wantItems(t, s, tt.want...)
			wantFile(t, s.ItemPath(0), filepath.Base(path))
			wantFile(t, s.ItemPath(1), tt.file)
			if exists(path) {
				t.Error("the icon is still on the desktop")
			}
			if got := s.Items[1].Origin; got != origin {
				t.Errorf("origin = %q, want %q", got, origin)
			}
		})
	}
}
