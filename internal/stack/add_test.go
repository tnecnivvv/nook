package stack

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// testDesktops returns two temp folders with files on the user's desktop.
func testDesktops(t *testing.T, files ...string) desktops {
	t.Helper()
	d := desktops{user: t.TempDir(), public: t.TempDir()}
	for _, f := range files {
		write(t, filepath.Join(d.user, f), f)
	}
	return d
}

func TestAccept(t *testing.T) {
	d := testDesktops(t, "Raft.url", "STEAM.LNK", "notes.txt")
	other := t.TempDir()
	write(t, filepath.Join(d.public, "Raft.url"), "x")
	write(t, filepath.Join(other, "Raft.url"), "x")
	if err := os.Mkdir(filepath.Join(d.user, "folder.lnk"), 0o755); err != nil {
		t.Fatal(err)
	}
	raft, steam := filepath.Join(d.user, "Raft.url"), filepath.Join(d.user, "STEAM.LNK")
	tests := []struct {
		name string
		path string
		want error
	}{
		{"url", raft, nil},
		{"lnk in capitals", steam, nil},
		{"not a shortcut", filepath.Join(d.user, "notes.txt"), ErrNotShortcut},
		{"folder", filepath.Join(d.user, "folder.lnk"), ErrNotShortcut},
		{"public desktop", filepath.Join(d.public, "Raft.url"), ErrPublicDesktop},
		{"other folder", filepath.Join(other, "Raft.url"), ErrNotDesktop},
		{"missing", filepath.Join(d.user, "gone.lnk"), os.ErrNotExist},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := d.check(tt.path); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
			// one wrong file refuses all of them.
			if got := d.accept([]string{raft, tt.path}); got != (tt.want == nil) {
				t.Errorf("accepted with another shortcut: %v", got)
			}
		})
	}
	if d.accept(nil) {
		t.Error("accepted no files")
	}
}

func TestAddAll(t *testing.T) {
	d := testDesktops(t, "Raft.url", "Steam.lnk", "notes.txt")
	path := func(f string) string { return filepath.Join(d.user, f) }
	s := newTestStack(t, d.user, "raft.url")
	added, failed, err := s.addAll([]string{path("Steam.lnk"), path("gone.lnk"), path("notes.txt"), path("Raft.url")}, d)
	if !errors.Is(err, os.ErrNotExist) || !errors.Is(err, ErrNotShortcut) {
		t.Errorf("error = %v", err)
	}
	if want := []Added{{path("Steam.lnk"), "Steam.lnk"}, {path("Raft.url"), "Raft (2).url"}}; !slices.Equal(added, want) {
		t.Errorf("added %v, want %v", added, want)
	}
	if want := []string{path("gone.lnk"), path("notes.txt")}; !slices.Equal(failed, want) {
		t.Errorf("failed %v, want %v", failed, want)
	}
	wantItems(t, s, "raft.url", "Steam.lnk", "Raft (2).url")
	wantFile(t, s.ItemPath(0), "raft.url")
	wantFile(t, s.ItemPath(1), "Steam.lnk")
	wantFile(t, s.ItemPath(2), "Raft.url")
	wantFile(t, path("notes.txt"), "notes.txt")
	if exists(path("Raft.url")) || exists(path("Steam.lnk")) {
		t.Error("a moved shortcut is still on the desktop")
	}
	if s.Items[1].Origin != d.user {
		t.Errorf("origin = %q", s.Items[1].Origin)
	}
}

// a shortcut that went in goes back to where it was.
func TestAddAllAndBack(t *testing.T) {
	d := testDesktops(t, "Raft.url")
	s := newTestStack(t, d.user)
	if _, _, err := s.addAll([]string{filepath.Join(d.user, "Raft.url")}, d); err != nil {
		t.Fatal(err)
	}
	if _, err := s.moveBack(0, d.user); err != nil {
		t.Fatal(err)
	}
	wantItems(t, s)
	wantFile(t, filepath.Join(d.user, "Raft.url"), "Raft.url")
}
