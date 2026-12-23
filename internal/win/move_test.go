package win

import (
	"os"
	"path/filepath"
	"testing"
)

// temp folders need no admin rights, so windows asks nothing here.
func TestMoveInto(t *testing.T) {
	from, to := t.TempDir(), t.TempDir()
	write := func(path, text string) {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(from, "Raft.url"), "raft")
	write(filepath.Join(from, "Steam.lnk"), "steam")
	write(filepath.Join(to, "Raft.url"), "old")
	paths := []string{filepath.Join(from, "Raft.url"), filepath.Join(from, "Steam.lnk")}
	if err := MoveInto(0, to, paths, []string{"Raft (2).url", "Steam.lnk"}); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"Raft.url": "old", "Raft (2).url": "raft", "Steam.lnk": "steam"} {
		if got, err := os.ReadFile(filepath.Join(to, name)); err != nil || string(got) != want {
			t.Errorf("%s holds %q, want %q, %v", name, got, want, err)
		}
	}
	if left, err := os.ReadDir(from); err != nil || len(left) != 0 {
		t.Errorf("%d files left, %v", len(left), err)
	}

	// a taken name never replaces the file there.
	write(paths[0], "new")
	if err := MoveInto(0, to, paths[:1], []string{"Raft.url"}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(to, "Raft.url")); err != nil || string(got) != "old" {
		t.Errorf("the file there now holds %q, %v", got, err)
	}
	if err := MoveInto(0, to, paths[:1], []string{"Gone.url"}); err == nil {
		t.Error("no error for a missing file")
	}
}
