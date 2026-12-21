package stack

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// useDataDir points nook's data folder to a temp folder and returns the stacks folder inside, which does not exist yet.
func useDataDir(t *testing.T) string {
	t.Helper()
	t.Setenv("LOCALAPPDATA", t.TempDir())
	root, err := Root()
	if err != nil {
		t.Fatal(err)
	}
	return root
}

// writeStack makes a stack folder by hand; without json it has no stack.json.
func writeStack(t *testing.T, root, id, json string, files ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, id, itemsDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if json != "" {
		write(t, filepath.Join(root, id, jsonName), json)
	}
	for _, f := range files {
		write(t, filepath.Join(root, id, itemsDir, f), f)
	}
}

func TestCreate(t *testing.T) {
	useDataDir(t)
	s, err := Create("Games")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Load(s.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Games" || len(got.Items) != 0 || len(s.ID) != 8 {
		t.Errorf("got %+v with id %q", got, s.ID)
	}
}

func TestLoad(t *testing.T) {
	desk, err := userDesktop()
	if err != nil {
		t.Fatal(err)
	}
	const two = `{"version":2,"name":"Games","items":[{"file":"Steam.lnk","origin":"C:\\a"},{"file":"Raft.url","origin":"C:\\b"}]}`
	tests := []struct {
		name  string
		json  string
		files []string
		want  []Item
		title string
		moved bool // the broken stack.json went to the broken folder
	}{
		{name: "order of the file", json: two, files: []string{"Raft.url", "Steam.lnk"}, want: []Item{{"Steam.lnk", `C:\a`}, {"Raft.url", `C:\b`}}, title: "Games"},
		{name: "shortcut gone", json: two, files: []string{"Raft.url"}, want: []Item{{"Raft.url", `C:\b`}}, title: "Games"},
		{name: "new shortcuts at the end", json: two, files: []string{"Z.lnk", "Steam.lnk", "a.lnk", "Raft.url"}, want: []Item{{"Steam.lnk", `C:\a`}, {"Raft.url", `C:\b`}, {"a.lnk", desk}, {"Z.lnk", desk}}, title: "Games"},
		{name: "other files ignored", json: two, files: []string{"Raft.url", "Steam.lnk", "notes.txt", "desktop.ini"}, want: []Item{{"Steam.lnk", `C:\a`}, {"Raft.url", `C:\b`}}, title: "Games"},
		{name: "no stack.json", files: []string{"Raft.url"}, want: []Item{{"Raft.url", desk}}},
		{name: "cut off", json: two[:40], files: []string{"Raft.url"}, want: []Item{{"Raft.url", desk}}, moved: true},
		{name: "only zeros after a power cut", json: "\x00\x00\x00\x00", files: []string{"Raft.url"}, want: []Item{{"Raft.url", desk}}, moved: true},
		{name: "null", json: "null", files: []string{"Raft.url"}, want: []Item{{"Raft.url", desk}}},
		{name: "version 1", json: `{"version":1,"name":"Old","items":[{"file":"Raft.url","origin":"C:\\b"}]}`, files: []string{"Raft.url"}, want: []Item{{"Raft.url", `C:\b`}}, title: "Old"},
		{name: "same entry twice", json: `{"version":2,"items":[{"file":"Raft.url","origin":"C:\\b"},{"file":"RAFT.URL","origin":"C:\\c"}]}`, files: []string{"Raft.url"}, want: []Item{{"Raft.url", `C:\b`}}},
		{name: "path out of the folder", json: `{"version":2,"items":[{"file":"..\\stack.json","origin":"C:\\b"},{"file":"..\\..\\x.lnk","origin":"C:\\b"}]}`, files: []string{"Raft.url"}, want: []Item{{"Raft.url", desk}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := useDataDir(t)
			writeStack(t, root, "0000000a", tt.json, tt.files...)
			write(t, filepath.Join(root, "0000000a", jsonTmp), "half")
			s, err := Load("0000000a")
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(s.Items, tt.want) || s.Name != tt.title {
				t.Errorf("got %q %+v, want %q %+v", s.Name, s.Items, tt.title, tt.want)
			}
			saved, err := readFile(filepath.Join(root, "0000000a", jsonName))
			if err != nil || !slices.Equal(saved.Items, tt.want) {
				t.Errorf("stack.json has %+v, %v", saved.Items, err)
			}
			for _, f := range tt.files {
				wantFile(t, filepath.Join(root, "0000000a", itemsDir, f), f)
			}
			if exists(filepath.Join(root, "0000000a", jsonTmp)) {
				t.Error("the temp file is still there")
			}
			broken, err := filepath.Glob(filepath.Join(filepath.Dir(root), "broken", "0000000a-*.json"))
			if err != nil || (len(broken) == 1) != tt.moved {
				t.Errorf("broken folder has %d files, %v", len(broken), err)
			}
		})
	}
}

func TestAllWithoutFolder(t *testing.T) {
	useDataDir(t)
	if stacks, err := All(); err != nil || stacks != nil {
		t.Errorf("got %v, %v", stacks, err)
	}
}

func TestAllLeavesOutNewerVersion(t *testing.T) {
	root := useDataDir(t)
	const newer = `{"version":99,"name":"Future"}`
	writeStack(t, root, "0000000a", newer, "Raft.url")
	writeStack(t, root, "0000000b", `{"version":2,"name":"Games","items":[]}`, "Steam.lnk")
	write(t, filepath.Join(root, "loose.txt"), "x")
	stacks, err := All()
	if !errors.Is(err, errNewerVersion) {
		t.Errorf("error = %v", err)
	}
	if len(stacks) != 1 || stacks[0].ID != "0000000b" {
		t.Errorf("got %d stacks", len(stacks))
	}
	wantFile(t, filepath.Join(root, "0000000a", jsonName), newer)
	wantFile(t, filepath.Join(root, "0000000a", itemsDir, "Raft.url"), "Raft.url")
}

func TestAddRefuses(t *testing.T) {
	pub, err := publicDesktop()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	write(t, filepath.Join(dir, "Raft.url"), "x")
	write(t, filepath.Join(dir, "notes.txt"), "x")
	if err := os.Mkdir(filepath.Join(dir, "folder.lnk"), 0o755); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, path string
		want       error
	}{
		{"not a shortcut", filepath.Join(dir, "notes.txt"), ErrNotShortcut},
		{"folder", filepath.Join(dir, "folder.lnk"), ErrNotShortcut},
		{"not on the desktop", filepath.Join(dir, "Raft.url"), ErrNotDesktop},
		{"missing on the public desktop", filepath.Join(pub, "nook test missing.lnk"), os.ErrNotExist},
	}
	s := newTestStack(t, dir, "Steam.lnk")
	for _, tt := range tests {
		if _, err := s.Add(tt.path); !errors.Is(err, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, err, tt.want)
		}
	}
	wantItems(t, s, "Steam.lnk")
	wantFile(t, filepath.Join(dir, "Raft.url"), "x")
}
