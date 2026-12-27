package stack

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/sys/windows"
)

// newTestStack makes a saved stack in a temp folder whose shortcuts came from origin; each file holds its own name.
func newTestStack(t *testing.T, origin string, files ...string) *Stack {
	t.Helper()
	s := &Stack{Name: "Test", dir: filepath.Join(t.TempDir(), "stack")}
	if err := os.MkdirAll(filepath.Join(s.dir, itemsDir), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		s.Items = append(s.Items, Item{File: f, Origin: origin})
		write(t, s.ItemPath(len(s.Items)-1), f)
	}
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	return s
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// wantFile checks that path exists and holds text.
func wantFile(t *testing.T, path, text string) {
	t.Helper()
	if got, err := os.ReadFile(path); err != nil || string(got) != text {
		t.Errorf("%s = %q, %v; want %q", filepath.Base(path), got, err, text)
	}
}

// wantItems checks the entries in memory and in stack.json.
func wantItems(t *testing.T, s *Stack, files ...string) {
	t.Helper()
	saved, err := readFile(filepath.Join(s.dir, jsonName))
	if err != nil {
		t.Fatal(err)
	}
	for _, items := range [][]Item{s.Items, saved.Items} {
		var got []string
		for _, it := range items {
			got = append(got, it.File)
		}
		if !slices.Equal(got, files) {
			t.Errorf("entries = %q, want %q", got, files)
		}
	}
}

// lock opens a file without sharing, so windows refuses to move or delete it until the test ends.
func lock(t *testing.T, path string) {
	t.Helper()
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = windows.CloseHandle(h) })
}

func TestMoveBack(t *testing.T) {
	tests := []struct {
		name  string
		gone  bool     // the origin folder no longer exists
		taken []string // files that are already where the shortcut goes
		want  string
	}{
		{name: "free name", want: "Raft.url"},
		{name: "name taken", taken: []string{"Raft.url"}, want: "Raft (2).url"},
		{name: "second name taken too", taken: []string{"Raft.url", "Raft (2).url"}, want: "Raft (3).url"},
		{name: "taken in other case", taken: []string{"RAFT.URL"}, want: "Raft (2).url"},
		{name: "origin gone", gone: true, want: "Raft.url"},
		{name: "origin gone and name taken", gone: true, taken: []string{"Raft.url"}, want: "Raft (2).url"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			origin, desk := t.TempDir(), t.TempDir()
			dst := origin
			if tt.gone {
				origin, dst = filepath.Join(origin, "gone"), desk
			}
			for _, f := range tt.taken {
				write(t, filepath.Join(dst, f), "other")
			}
			s := newTestStack(t, origin, "Steam.lnk", "Raft.url", "Discord.lnk")
			b, err := s.moveBack(1, desk)
			if err != nil {
				t.Fatal(err)
			}
			if want := (Back{File: "Raft.url", Path: filepath.Join(dst, tt.want)}); b != want {
				t.Errorf("got %+v, want %+v", b, want)
			}
			wantFile(t, b.Path, "Raft.url")
			for _, f := range tt.taken {
				wantFile(t, filepath.Join(dst, f), "other")
			}
			wantItems(t, s, "Steam.lnk", "Discord.lnk")
		})
	}
}

func TestMoveBackFails(t *testing.T) {
	desk := t.TempDir()
	s := newTestStack(t, desk, "Steam.lnk", "Raft.url")
	lock(t, s.ItemPath(1))
	if b, err := s.moveBack(1, desk); err == nil || b != (Back{}) {
		t.Errorf("got %+v, %v; want an error and no path", b, err)
	}
	wantItems(t, s, "Steam.lnk", "Raft.url")
}

func TestMoveBackLastEntryKeepsStack(t *testing.T) {
	desk := t.TempDir()
	s := newTestStack(t, desk, "Raft.url")
	if _, err := s.moveBack(0, desk); err != nil {
		t.Fatal(err)
	}
	wantItems(t, s)
}

func TestDeleteFails(t *testing.T) {
	s := newTestStack(t, t.TempDir(), "Steam.lnk", "Raft.url")
	if err := os.Remove(s.ItemPath(1)); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(1); err == nil {
		t.Error("no error for a missing file")
	}
	wantItems(t, s, "Steam.lnk", "Raft.url")
}

func TestDissolve(t *testing.T) {
	desk := t.TempDir()
	write(t, filepath.Join(desk, "Raft.url"), "other")
	s := newTestStack(t, desk, "Steam.lnk", "Raft.url")
	backs, err := s.dissolve(desk)
	if err != nil {
		t.Fatal(err)
	}
	want := []Back{{"Steam.lnk", filepath.Join(desk, "Steam.lnk")}, {"Raft.url", filepath.Join(desk, "Raft (2).url")}}
	if !slices.Equal(backs, want) {
		t.Errorf("got %+v, want %+v", backs, want)
	}
	wantFile(t, filepath.Join(desk, "Raft.url"), "other")
	if !s.Gone() {
		t.Error("stack folder is still there")
	}
}

func TestDissolveKeepsWhatCannotMove(t *testing.T) {
	desk := t.TempDir()
	s := newTestStack(t, desk, "Steam.lnk", "Raft.url", "Discord.lnk")
	lock(t, s.ItemPath(1))
	backs, err := s.dissolve(desk)
	if err == nil {
		t.Error("no error for a locked file")
	}
	if len(backs) != 2 {
		t.Errorf("%d shortcuts went back, want 2", len(backs))
	}
	wantItems(t, s, "Raft.url")
	if s.Gone() {
		t.Error("stack counts as gone with a shortcut left")
	}
	if _, err := os.Stat(s.ItemPath(0)); err != nil {
		t.Errorf("the locked shortcut is gone: %v", err)
	}
}

func TestOnDesktop(t *testing.T) {
	desk, err := userDesktop()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, path string
		want       bool
	}{
		{"on the desktop", filepath.Join(desk, "Raft.url"), true},
		{"folder on the desktop", filepath.Join(desk, "Games", "Raft.url"), false},
		{"somewhere else", filepath.Join(t.TempDir(), "Raft.url"), false},
	}
	for _, tt := range tests {
		if got := (Back{File: "Raft.url", Path: tt.path}).OnDesktop(); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestMoveInto(t *testing.T) {
	origin, desk := t.TempDir(), t.TempDir()
	s := newTestStack(t, origin, "Raft.url", "Steam.lnk", "Discord.lnk")
	write(t, filepath.Join(desk, "Raft.url"), "other")

	b, err := s.moveInto(0, desk)
	if want := (Back{File: "Raft.url", Path: filepath.Join(desk, "Raft (2).url")}); err != nil || b != want {
		t.Fatalf("got %+v, %v; want %+v", b, err, want)
	}
	wantFile(t, b.Path, "Raft.url")
	wantFile(t, filepath.Join(desk, "Raft.url"), "other")
	wantItems(t, s, "Steam.lnk", "Discord.lnk")

	// a file that can't be moved stays in the stack.
	lock(t, s.ItemPath(1))
	if b, err := s.moveInto(1, desk); err == nil || b.Path != "" {
		t.Errorf("locked file: got %+v, %v", b, err)
	}
	wantItems(t, s, "Steam.lnk", "Discord.lnk")
}
