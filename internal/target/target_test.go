package target

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinkState(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "app.exe")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(dir, "old", "app.exe")
	tests := []struct {
		name     string
		to       string
		notFound bool // what the search of windows says
		searched bool
		want     State
	}{
		{"file is there", file, true, false, Alive},
		{"folder is there", dir, true, false, Alive},
		{"gone", gone, true, true, Missing},
		{"moved, windows finds it", gone, false, true, Alive},
		{"store app without a path", "", true, false, Alive},
		{"network share", `\\server.invalid\share\app.exe`, true, false, Alive},
		{"path without a drive", `app.exe`, true, false, Alive},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			searched := false
			got := linkState(tt.to, func() bool { searched = true; return tt.notFound })
			if got != tt.want || searched != tt.searched {
				t.Errorf("state %d, searched %v, want %d, %v", got, searched, tt.want, tt.searched)
			}
		})
	}
}

func TestCheckWithoutJudging(t *testing.T) {
	dir := t.TempDir()
	web := filepath.Join(dir, "web.url")
	if err := os.WriteFile(web, []byte("[InternetShortcut]\r\nURL=https://example.com\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var s Scan
	for _, path := range []string{web, filepath.Join(dir, "gone.url"), filepath.Join(dir, "note.txt")} {
		if got := s.Check(path); got != Alive {
			t.Errorf("%s: state %d, want alive", filepath.Base(path), got)
		}
	}
	if s.read {
		t.Error("steam's libraries were read without a steam shortcut")
	}
}
