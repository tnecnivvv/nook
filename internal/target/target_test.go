package target

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"

	"nook/internal/win"
)

func TestLinkState(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "app.exe")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	free := freeDrive(t)
	gone := filepath.Join(dir, "old", "app.exe")
	tests := []struct {
		name     string
		to       string
		search   bool
		notFound bool // what the search of windows says
		searched bool
		want     State
	}{
		{"file is there", file, true, true, false, Alive},
		{"folder is there", dir, true, true, false, Alive},
		{"gone", gone, true, true, true, Missing},
		{"moved, windows finds it", gone, true, false, true, Alive},
		{"store app without a path", "", true, true, false, Alive},
		{"network share", `\\server.invalid\share\app.exe`, true, true, false, Alive},
		{"drive is not there", free + `\app.exe`, true, true, true, Missing},
		{"drive has another letter now", free + `\app.exe`, true, false, true, Alive},
		{"path without a drive", `app.exe`, true, true, false, Alive},
		{"known missing, still gone", gone, false, false, false, Missing},
		{"known missing, back at its path", file, false, true, false, Alive},
		{"known missing, drive is not there", free + `\app.exe`, false, false, false, Missing},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			searched := false
			got := linkState(tt.to, tt.search, func() bool { searched = true; return tt.notFound })
			if got != tt.want || searched != tt.searched {
				t.Errorf("state %d, searched %v, want %d, %v", got, searched, tt.want, tt.searched)
			}
		})
	}
}

// freeDrive returns a drive like "Q:" that does not exist and is no network drive.
func freeDrive(t *testing.T) string {
	used, err := windows.GetLogicalDrives()
	if err != nil {
		t.Fatal(err)
	}
	for c := 'Z'; c >= 'D'; c-- {
		if d := string(c) + ":"; used>>(c-'A')&1 == 0 && !win.IsNetworkDrive(d) {
			return d
		}
	}
	t.Skip("every drive letter is in use")
	return ""
}

func TestCheckWithoutJudging(t *testing.T) {
	dir := t.TempDir()
	web := filepath.Join(dir, "web.url")
	if err := os.WriteFile(web, []byte("[InternetShortcut]\r\nURL=https://example.com\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var s Scan
	for _, path := range []string{web, filepath.Join(dir, "gone.url"), filepath.Join(dir, "note.txt")} {
		if got := s.Check(path, true); got != Alive {
			t.Errorf("%s: state %d, want alive", filepath.Base(path), got)
		}
	}
	if s.read {
		t.Error("steam's libraries were read without a steam shortcut")
	}
}
