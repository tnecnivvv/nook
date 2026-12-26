package stack

import (
	"path/filepath"
	"testing"
)

func TestTransfer(t *testing.T) {
	tests := []struct {
		name string
		in   []string // files already in the other stack
		want string
	}{
		{"free name", []string{"Steam.lnk"}, "Raft.url"},
		{"empty stack", nil, "Raft.url"},
		{"name taken", []string{"Raft.url"}, "Raft (2).url"},
		{"taken in other case", []string{"RAFT.URL", "Steam.lnk"}, "Raft (2).url"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origin, other := t.TempDir(), t.TempDir()
			s := newTestStack(t, origin, "a.url", "Raft.url", "b.url")
			to := newTestStack(t, other, tt.in...)
			b, err := s.Transfer(1, to)
			if err != nil {
				t.Fatal(err)
			}
			if want := (Back{File: "Raft.url", Path: filepath.Join(to.dir, itemsDir, tt.want)}); b != want {
				t.Errorf("got %+v, want %+v", b, want)
			}
			wantItems(t, s, "a.url", "b.url")
			wantItems(t, to, append(tt.in, tt.want)...)
			for i, f := range tt.in {
				wantFile(t, to.ItemPath(i), f)
			}
			last := len(to.Items) - 1
			wantFile(t, to.ItemPath(last), "Raft.url")
			// loading must keep the origin, not take the desktop.
			if err := to.Reconcile(); err != nil {
				t.Fatal(err)
			}
			if got := to.Items[last].Origin; got != origin {
				t.Errorf("origin = %q, want %q", got, origin)
			}
		})
	}
}

func TestTransferFails(t *testing.T) {
	s := newTestStack(t, t.TempDir(), "a.url", "Raft.url")
	to := newTestStack(t, t.TempDir(), "Steam.lnk")
	lock(t, s.ItemPath(1))
	if b, err := s.Transfer(1, to); err == nil || b.Path != "" {
		t.Fatalf("got %+v, %v for a locked file", b, err)
	}
	wantItems(t, s, "a.url", "Raft.url")
	wantItems(t, to, "Steam.lnk")
}

// a stack.json that can't be written must not cost or double the shortcut.
func TestTransferNotSaved(t *testing.T) {
	for _, source := range []bool{true, false} {
		s := newTestStack(t, t.TempDir(), "a.url", "Raft.url")
		to := newTestStack(t, t.TempDir(), "Steam.lnk")
		broken := to
		if source {
			broken = s
		}
		lock(t, filepath.Join(broken.dir, jsonName))
		b, err := s.Transfer(1, to)
		if err == nil || b.Path == "" {
			t.Fatalf("source %v: got %+v, %v", source, b, err)
		}
		wantFile(t, b.Path, "Raft.url")
		if exists(filepath.Join(s.dir, itemsDir, "Raft.url")) {
			t.Errorf("source %v: the file is in both stacks", source)
		}
		if len(s.Items) != 1 || len(to.Items) != 2 {
			t.Errorf("source %v: %d and %d entries, want 1 and 2", source, len(s.Items), len(to.Items))
		}
	}
}

// the last shortcut of two goes back to its origin, the moved one stays.
func TestTransferThenDissolve(t *testing.T) {
	origin, desk := t.TempDir(), t.TempDir()
	s := newTestStack(t, origin, "a.url", "Raft.url")
	to := newTestStack(t, desk, "Steam.lnk")
	if _, err := s.Transfer(1, to); err != nil {
		t.Fatal(err)
	}
	if _, err := s.dissolve(desk); err != nil {
		t.Fatal(err)
	}
	if !s.Gone() {
		t.Error("the stack is still there")
	}
	wantFile(t, filepath.Join(origin, "a.url"), "a.url")
	if _, err := to.dissolve(desk); err != nil {
		t.Fatal(err)
	}
	wantFile(t, filepath.Join(origin, "Raft.url"), "Raft.url")
	wantFile(t, filepath.Join(desk, "Steam.lnk"), "Steam.lnk")
}
