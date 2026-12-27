package stack

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLost(t *testing.T) {
	tests := []struct {
		name string
		file string
		gone bool // the file was moved away
		want bool
		left []string
	}{
		{"moved away", "Raft.url", true, true, []string{"a.url", "b.url"}},
		// a program can say "moved" and leave the file where it is.
		{"still there", "Raft.url", false, false, []string{"a.url", "Raft.url", "b.url"}},
		{"no entry", "gone.url", false, false, []string{"a.url", "Raft.url", "b.url"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStack(t, t.TempDir(), "a.url", "Raft.url", "b.url")
			if tt.gone {
				if err := os.Rename(s.ItemPath(1), filepath.Join(t.TempDir(), "Raft.url")); err != nil {
					t.Fatal(err)
				}
			}
			if got, err := s.Lost(tt.file); got != tt.want || err != nil {
				t.Errorf("got %v, %v", got, err)
			}
			wantItems(t, s, tt.left...)
		})
	}
}

// the file can go some time after the first look.
func TestLostLater(t *testing.T) {
	s := newTestStack(t, t.TempDir(), "a.url", "Raft.url")
	if got, err := s.Lost("Raft.url"); got || err != nil {
		t.Fatalf("got %v, %v while the file is there", got, err)
	}
	if err := os.Remove(s.ItemPath(1)); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Lost("Raft.url"); !got || err != nil {
		t.Errorf("got %v, %v after it was gone", got, err)
	}
	wantItems(t, s, "a.url")
}

func TestLostNotSaved(t *testing.T) {
	s := newTestStack(t, t.TempDir(), "a.url", "Raft.url")
	if err := os.Remove(s.ItemPath(1)); err != nil {
		t.Fatal(err)
	}
	lock(t, filepath.Join(s.dir, jsonName))
	if got, err := s.Lost("Raft.url"); !got || err == nil {
		t.Errorf("got %v, %v", got, err)
	}
	if len(s.Items) != 1 {
		t.Errorf("%d entries, want 1", len(s.Items))
	}
}
