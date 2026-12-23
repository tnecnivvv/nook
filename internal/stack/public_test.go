package stack

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"nook/internal/win"
)

// moveSome moves the first n files like windows would, then returns err.
func moveSome(n int, err error) mover {
	return func(dir string, paths, names []string) error {
		for i := range min(n, len(paths)) {
			if e := os.Rename(paths[i], filepath.Join(dir, names[i])); e != nil {
				return e
			}
		}
		return err
	}
}

func TestFetchAndAdd(t *testing.T) {
	failure := errors.New("disk full")
	tests := []struct {
		name   string
		paths  []string // P is the public desktop, U the user's
		move   mover
		want   []string // in the stack after "Raft.url"
		failed []string
		err    error
	}{
		{"accepted", []string{"P/Steam.lnk"}, moveSome(9, nil), []string{"Steam.lnk"}, nil, nil},
		{"name taken in the stack", []string{"P/Raft.url"}, moveSome(9, nil), []string{"Raft (2).url"}, nil, nil},
		{"order stays", []string{"P/Steam.lnk", "U/b.lnk", "P/Raft.url"}, moveSome(9, nil), []string{"Steam.lnk", "b.lnk", "Raft (2).url"}, nil, nil},
		{"same name on both desktops", []string{"U/Steam.lnk", "P/Steam.lnk"}, moveSome(9, nil), []string{"Steam (2).lnk", "Steam.lnk"}, nil, nil},
		{"declined", []string{"P/Steam.lnk"}, moveSome(0, win.ErrStopped), nil, nil, nil},
		{"declined, the user's one goes in", []string{"P/Steam.lnk", "U/b.lnk"}, moveSome(0, win.ErrStopped), []string{"b.lnk"}, nil, nil},
		{"stopped after one", []string{"P/Steam.lnk", "P/Raft.url"}, moveSome(1, win.ErrStopped), []string{"Steam.lnk"}, nil, nil},
		{"error", []string{"P/Steam.lnk"}, moveSome(0, failure), nil, []string{"P/Steam.lnk"}, failure},
		{"nothing moved without an error", []string{"P/Steam.lnk"}, moveSome(0, nil), nil, []string{"P/Steam.lnk"}, errNotFetched},
		{"missing", []string{"P/gone.lnk"}, moveSome(9, nil), nil, []string{"P/gone.lnk"}, os.ErrNotExist},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := testDesktops(t, "Steam.lnk", "b.lnk")
			write(t, filepath.Join(d.public, "Steam.lnk"), "public Steam.lnk")
			write(t, filepath.Join(d.public, "Raft.url"), "public Raft.url")
			full := func(p string) string {
				if p[0] == 'P' {
					return filepath.Join(d.public, p[2:])
				}
				return filepath.Join(d.user, p[2:])
			}
			var paths, wantFailed []string
			for _, p := range tt.paths {
				paths = append(paths, full(p))
			}
			for _, p := range tt.failed {
				wantFailed = append(wantFailed, full(p))
			}
			s := newTestStack(t, d.user, "Raft.url")
			added, failed, err := s.addAll(paths, d, s.fetch(paths, d, tt.move))
			if !errors.Is(err, tt.err) {
				t.Errorf("error = %v, want %v", err, tt.err)
			}
			if !slices.Equal(failed, wantFailed) {
				t.Errorf("failed %v, want %v", failed, wantFailed)
			}
			if len(added) != len(tt.want) {
				t.Errorf("added %v, want %v", added, tt.want)
			}
			wantItems(t, s, append([]string{"Raft.url"}, tt.want...)...)
			for i, it := range s.Items {
				if it.Origin != d.user || !exists(s.ItemPath(i)) {
					t.Errorf("%s: origin %q, exists %v", it.File, it.Origin, exists(s.ItemPath(i)))
				}
			}
			// a shortcut is either in the stack or where it was.
			for _, p := range paths {
				in := slices.ContainsFunc(added, func(a Added) bool { return a.Path == p })
				if filepath.Base(p) != "gone.lnk" && in == exists(p) {
					t.Errorf("%s: in the stack %v, still there %v", p, in, exists(p))
				}
			}
		})
	}
}

// back from the stack it lies on the user's desktop.
func TestPublicBack(t *testing.T) {
	d := testDesktops(t)
	path := filepath.Join(d.public, "Steam.lnk")
	write(t, path, "steam")
	s := newTestStack(t, d.user)
	if _, _, err := s.addAll([]string{path}, d, s.fetch([]string{path}, d, moveSome(9, nil))); err != nil {
		t.Fatal(err)
	}
	if _, err := s.dissolve(d.user); err != nil {
		t.Fatal(err)
	}
	wantFile(t, filepath.Join(d.user, "Steam.lnk"), "steam")
	if exists(path) {
		t.Error("the shortcut is on the public desktop again")
	}
}

// reconcile can find a fetched file before it is added.
func TestFetchedAndReconciled(t *testing.T) {
	d := testDesktops(t)
	path := filepath.Join(d.public, "Steam.lnk")
	write(t, path, "steam")
	s := newTestStack(t, d.user)
	got := s.fetch([]string{path}, d, moveSome(9, nil))
	if err := s.Reconcile(); err != nil {
		t.Fatal(err)
	}
	if added, _, err := s.addAll([]string{path}, d, got); err != nil || len(added) != 1 {
		t.Errorf("added %v, %v", added, err)
	}
	wantItems(t, s, "Steam.lnk")
}

func TestFillPublic(t *testing.T) {
	tests := []struct {
		name  string
		paths []string
		move  mover
		want  []string
	}{
		{"accepted", []string{"P/Steam.lnk", "U/b.lnk"}, moveSome(9, nil), []string{"Steam.lnk", "b.lnk"}},
		{"declined, one left", []string{"P/Steam.lnk", "U/b.lnk"}, moveSome(0, win.ErrStopped), nil},
		{"declined, two left", []string{"P/Steam.lnk", "U/b.lnk", "U/c.lnk"}, moveSome(0, win.ErrStopped), []string{"b.lnk", "c.lnk"}},
		{"both declined", []string{"P/Steam.lnk", "P/Raft.url"}, moveSome(0, win.ErrStopped), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			useDataDir(t)
			d := testDesktops(t, "b.lnk", "c.lnk")
			write(t, filepath.Join(d.public, "Steam.lnk"), "Steam.lnk")
			write(t, filepath.Join(d.public, "Raft.url"), "Raft.url")
			var paths []string
			for _, p := range tt.paths {
				dir := d.user
				if p[0] == 'P' {
					dir = d.public
				}
				paths = append(paths, filepath.Join(dir, p[2:]))
			}
			s, err := Create("")
			if err != nil {
				t.Fatal(err)
			}
			_, failed, err := s.fill(paths, d, s.fetch(paths, d, tt.move))
			if err != nil || len(failed) != 0 {
				t.Errorf("failed %v, %v", failed, err)
			}
			if s.Gone() != (tt.want == nil) {
				t.Fatalf("stack holds %v", s.Items)
			}
			if tt.want != nil {
				wantItems(t, s, tt.want...)
				return
			}
			for _, p := range paths {
				wantFile(t, p, filepath.Base(p))
			}
		})
	}
}
