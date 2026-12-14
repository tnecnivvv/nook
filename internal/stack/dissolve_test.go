package stack

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// stackJSON returns a stack.json whose shortcuts came from origin.
func stackJSON(t *testing.T, origin string, files ...string) string {
	t.Helper()
	f := file{Version: formatVersion}
	for _, name := range files {
		f.Items = append(f.Items, Item{File: name, Origin: origin})
	}
	data, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestDissolveAll(t *testing.T) {
	root, origin := useDataDir(t), t.TempDir()
	for i := range 20 {
		var files []string
		for n := range 20 {
			files = append(files, fmt.Sprintf("App %d-%d.lnk", i, n))
		}
		files = append(files, "Raft.url")
		writeStack(t, root, fmt.Sprintf("%08x", i), stackJSON(t, origin, files...), files...)
	}
	renames, err := DissolveAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(renames) != 19 || renames[0] != (Rename{"Raft.url", "Raft (2).url"}) || renames[18].New != "Raft (20).url" {
		t.Errorf("renames = %v", renames)
	}
	back, err := os.ReadDir(origin)
	if err != nil || len(back) != 20*21 {
		t.Errorf("%d files came back, %v", len(back), err)
	}
	if exists(root) {
		t.Error("the stacks folder is still there")
	}
}

func TestDissolveAllKeepsStackItCannotRead(t *testing.T) {
	root, origin := useDataDir(t), t.TempDir()
	writeStack(t, root, "0000000a", `{"version":99}`, "Raft.url")
	writeStack(t, root, "0000000b", stackJSON(t, origin, "Steam.lnk"), "Steam.lnk")
	if _, err := DissolveAll(); err == nil {
		t.Error("no error for a stack from a newer version")
	}
	wantFile(t, filepath.Join(root, "0000000a", itemsDir, "Raft.url"), "Raft.url")
	wantFile(t, filepath.Join(origin, "Steam.lnk"), "Steam.lnk")
}

// TestDissolveAfterCrash stops after the first file went back but before stack.json was saved.
func TestDissolveAfterCrash(t *testing.T) {
	root, origin := useDataDir(t), t.TempDir()
	writeStack(t, root, "0000000a", stackJSON(t, origin, "Raft.url", "Steam.lnk"), "Steam.lnk")
	write(t, filepath.Join(origin, "Raft.url"), "Raft.url")
	if renames, err := DissolveAll(); err != nil || renames != nil {
		t.Errorf("got %v, %v", renames, err)
	}
	wantFile(t, filepath.Join(origin, "Raft.url"), "Raft.url")
	wantFile(t, filepath.Join(origin, "Steam.lnk"), "Steam.lnk")
}

func TestDissolveKeepsOtherFiles(t *testing.T) {
	desk := t.TempDir()
	s := newTestStack(t, desk, "Raft.url")
	other := filepath.Join(s.dir, itemsDir, "notes.txt")
	write(t, other, "mine")
	if _, err := s.dissolve(desk); err == nil {
		t.Error("no error although the folder is not empty")
	}
	wantFile(t, other, "mine")
	wantFile(t, filepath.Join(desk, "Raft.url"), "Raft.url")
	if s.Gone() {
		t.Error("stack counts as gone")
	}
}

func TestDissolveNames(t *testing.T) {
	desk := t.TempDir()
	names := []string{"Überblick ß.lnk", "🎮 Spiele.url", "العربية.lnk", "a.b.c.url", " leading.lnk"}
	s := newTestStack(t, desk, names...)
	read := s.ItemPath(0)
	if err := os.Chmod(read, 0o444); err != nil {
		t.Fatal(err)
	}
	backs, err := s.dissolve(desk)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, b := range backs {
		got = append(got, filepath.Base(b.Path))
		wantFile(t, b.Path, b.File)
	}
	if !slices.Equal(got, names) {
		t.Errorf("got %q, want %q", got, names)
	}
	// windows refuses to delete a read only file when the temp folder is cleaned up.
	if err := os.Chmod(filepath.Join(desk, names[0]), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDissolveLongestName(t *testing.T) {
	desk := t.TempDir()
	name := strings.Repeat("a", 251) + ".lnk"
	write(t, filepath.Join(desk, name), "other")
	s := newTestStack(t, desk, name)
	backs, err := s.dissolve(desk)
	if err != nil {
		t.Fatal(err)
	}
	wantFile(t, filepath.Join(desk, name), "other")
	wantFile(t, backs[0].Path, name)
}

// TestLeftoverOfDissolve covers a nook that was ended after the items folder was removed but before the rest was.
func TestLeftoverOfDissolve(t *testing.T) {
	root, origin := useDataDir(t), t.TempDir()
	writeStack(t, root, "0000000a", stackJSON(t, origin), "x.lnk")
	write(t, filepath.Join(root, "0000000a", jsonTmp), "half")
	if err := os.RemoveAll(filepath.Join(root, "0000000a", itemsDir)); err != nil {
		t.Fatal(err)
	}
	writeStack(t, root, "0000000b", stackJSON(t, origin, "Steam.lnk"), "Steam.lnk")
	if err := os.MkdirAll(filepath.Join(root, "mine"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "mine", "notes.txt"), "mine")
	stacks, err := All()
	if err == nil {
		t.Error("no error for a folder that is not a stack")
	}
	if len(stacks) != 1 || stacks[0].ID != "0000000b" {
		t.Errorf("got %d stacks", len(stacks))
	}
	if exists(filepath.Join(root, "0000000a")) {
		t.Error("the leftover is still there")
	}
	wantFile(t, filepath.Join(root, "mine", "notes.txt"), "mine")
}
