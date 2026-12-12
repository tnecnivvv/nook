package stack

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestReadFile(t *testing.T) {
	tests := []struct {
		name string
		data string
		want file
		err  error
	}{
		{
			name: "version 1 has no position",
			data: `{"version":1,"name":"Games","items":[{"file":"Raft.url","origin":"C:\\Desk"}]}`,
			want: file{Version: 1, Name: "Games", Items: []Item{{File: "Raft.url", Origin: `C:\Desk`}}},
		},
		{
			name: "version 2 with position",
			data: `{"version":2,"name":"Games","pos":{"monitor":"\\\\.\\DISPLAY2","x":1824,"y":16},"items":[]}`,
			want: file{Version: 2, Name: "Games", Pos: &Pos{Monitor: `\\.\DISPLAY2`, X: 1824, Y: 16}, Items: []Item{}},
		},
		{
			name: "version 2 without position",
			data: `{"version":2,"name":"","items":[]}`,
			want: file{Version: 2, Items: []Item{}},
		},
		{
			name: "newer version",
			data: `{"version":3,"name":"Games","items":[]}`,
			err:  errNewerVersion,
		},
		{
			name: "broken json",
			data: `{"version":2,`,
			err:  errBroken,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), jsonName)
			if err := os.WriteFile(path, []byte(tt.data), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := readFile(path)
			if !errors.Is(err, tt.err) {
				t.Fatalf("error = %v, want %v", err, tt.err)
			}
			if tt.err == nil && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSaveWritesVersion2(t *testing.T) {
	tests := []struct {
		name string
		pos  *Pos
	}{
		{"without position", nil},
		{"with position", &Pos{Monitor: `\\.\DISPLAY1`, X: 300, Y: -20}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Stack{Name: "Tools", Pos: tt.pos, dir: t.TempDir()}
			if err := s.save(); err != nil {
				t.Fatal(err)
			}
			got, err := readFile(filepath.Join(s.dir, jsonName))
			if err != nil {
				t.Fatal(err)
			}
			want := file{Version: 2, Name: "Tools", Pos: tt.pos, Items: []Item{}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestSetName(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"plain", "Games", "Games"},
		{"spaces around are dropped", "  Spiele für Ö  ", "Spiele für Ö"},
		{"only spaces become empty", "   ", ""},
		{"empty stays empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Stack{Name: "Old", dir: t.TempDir()}
			if err := s.SetName(tt.in); err != nil {
				t.Fatal(err)
			}
			got, err := readFile(filepath.Join(s.dir, jsonName))
			if err != nil {
				t.Fatal(err)
			}
			if s.Name != tt.want || got.Name != tt.want {
				t.Errorf("name = %q, saved %q; want %q", s.Name, got.Name, tt.want)
			}
		})
	}
}

func TestSetNameKeepsOldNameOnError(t *testing.T) {
	s := &Stack{Name: "Old", dir: filepath.Join(t.TempDir(), "missing")}
	if err := s.SetName("New"); err == nil {
		t.Fatal("no error for a missing folder")
	}
	if s.Name != "Old" {
		t.Errorf("name = %q, want %q", s.Name, "Old")
	}
}
