package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name string
		text string // no file when empty
		want Settings
		bad  bool
	}{
		{"missing", "", Settings{}, false},
		{"decided", `{"autostartDecided": true}`, Settings{AutostartDecided: true}, false},
		{"empty object", `{}`, Settings{}, false},
		{"unknown field", `{"autostartDecided": true, "color": "red"}`, Settings{AutostartDecided: true}, false},
		{"cut off", `{"autostartDecided": tr`, Settings{}, true},
		{"wrong type", `{"autostartDecided": "yes"}`, Settings{}, true},
		{"only zeros", "\x00\x00\x00", Settings{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("LOCALAPPDATA", t.TempDir())
			path, err := Path()
			if err != nil {
				t.Fatal(err)
			}
			if tt.text != "" {
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(tt.text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			got, err := Load()
			if got != tt.want || (err != nil) != tt.bad {
				t.Errorf("got %+v, %v", got, err)
			}
			// saving works from every state, also over a broken file.
			want := Settings{AutostartDecided: true}
			if err := want.Save(); err != nil {
				t.Fatal(err)
			}
			if got, err := Load(); got != want || err != nil {
				t.Errorf("after saving: %+v, %v", got, err)
			}
		})
	}
}
